// templrx browser runtime.
//
// Components compiled from Go render to an HTML string. The runtime morphs the
// string into the DOM (with the idiomorph bundled in Turbo), dispatches events
// to the Go closures, and drives the lifecycle of Externals.
//
// User TypeScript imports this module as "templrx".

import { Idiomorph, morphChildren } from "templrx:turbo";
import { ClearChildren, EscapeString, GetChildren } from "templrx:shim/templ";
import { equal } from "templrx:builtin";


const components = new Map(); // name -> { fn, decode }
const externalSetups = new Map(); // name -> setup
const persisted = new Map(); // key -> State
const roots = new WeakMap(); // <templrx-component> -> Root
const mountedExternals = new WeakMap(); // <templrx-external> -> Mounted

// ---- public API ----

/**
 * Declares the implementation of an External.
 *
 * The setup function runs once when the External appears on screen (mount).
 * `props` always holds the latest values. Register `onUpdate` to react to
 * prop changes and `onUnmount` to clean up.
 */
export function defineExternal(setup) {
	return setup;
}

export function registerComponent(name, fn, decode) {
	components.set(name, { fn, decode });
}

export function registerExternal(name, setup) {
	externalSetups.set(name, setup);
}

// ---- rendering ----

// The render in progress. Rendering is synchronous, so a module-level
// variable is enough.
let rendering = null;

// Buffer collects a render as alternating parts: even indices hold the
// literal HTML of templates (written by templ through WriteStatic), odd ones
// the dynamic output between them (values, attributes, raw HTML). Literals are
// kept as they are, not joined, so that comparing them with the last render
// compares the same string constants.
class Buffer {
	parts = [""];
	WriteStatic(x) {
		const p = this.parts;
		if (p.length % 2 === 1) p.push("");
		p.push(x);
	}
	WriteString(x) {
		const p = this.parts;
		if (p.length % 2 === 0) p[p.length - 1] += x;
		else p.push(x);
		return [x.length, null];
	}
	Write(b) {
		this.WriteString(new TextDecoder().decode(new Uint8Array(b)));
		return [b.length, null];
	}
}

const rootContext = { Err: () => null, Value: () => null, children: null };

let nextInstanceId = 0;

// Instance is one component on the page: its state, its children, and what
// its last render registered (handlers, Externals). A nested instance renders
// into <templrx-component id="rx-<id>" data-rx-id="<id>">, so it can render
// again on its own when only its state changed, and idiomorph matches it by id
// when its parent renders again. Externals are addressed as
// "<instance id>.<index>" for the same reason.
class Instance {
	constructor(root, parent, path) {
		this.id = nextInstanceId++;
		this.root = root;
		this.parent = parent;
		this.path = path;
		this.states = [];
		this.children = new Map();
		this.cursor = 0;
		this.childCounts = new Map();
		this.seen = new Set();
		this.handlers = []; // { type, handler } in the order they were rendered
		this.handlerTypes = new Set();
		this.handlerIndex = null; // element -> its handlers, built on the first event
		this.externals = [];
		this.disposed = false;
		root.instances.set(this.id, this);
		// The templ component and context of the last render, to render this
		// instance again without its parent. inner closes over the props.
		this.inner = null;
		this.ctx = null;
		this.props = null; // snapshot of the last props, if they can be compared
		this.patch = null; // the last render's parts and hole map, while they describe the DOM
	}

	begin(r, inner, ctx) {
		this.cursor = 0;
		this.childCounts = new Map();
		this.seen = new Set();
		this.inner = inner;
		this.ctx = ctx;
		// The previous handlers stay callable until the new DOM is in place.
		this.nextHandlers = [];
		this.nextExternals = [];
		r.rendered.push(this);
	}

	commit() {
		this.handlers = this.nextHandlers;
		this.handlerTypes = new Set(this.handlers.map((h) => h.type));
		this.handlerIndex = null;
		this.externals = this.nextExternals;
	}

	// handlersOf returns the handlers of el, an element this instance rendered.
	// Handler attributes carry no id, so that re-rendering the same markup
	// gives equal elements (and removing a row does not renumber the rows
	// after it). The elements of this instance with handler attributes are in
	// the order the handlers were rendered.
	handlersOf(el, scope) {
		// The index is built up to el only, and resumed by later events.
		let x = this.handlerIndex;
		if (x === null) {
			const types = [...this.handlerTypes];
			const nodes = scope.querySelectorAll(types.map((t) => `[data-rx-on-${t}]`).join(","));
			x = this.handlerIndex = { map: new Map(), types, nodes, pos: 0, offset: 0 };
		}
		while (!x.map.has(el) && x.pos < x.nodes.length) {
			const node = x.nodes[x.pos++];
			if (node.parentElement.closest("templrx-component, templrx-slot, templrx-external:not([data-children])") !== scope) continue;
			const n = x.types.reduce((n, t) => n + (node.hasAttribute(`data-rx-on-${t}`) ? 1 : 0), 0);
			x.map.set(node, this.handlers.slice(x.offset, x.offset + n));
			x.offset += n;
		}
		return x.map.get(el) ?? [];
	}

	end() {
		for (const [key, c] of this.children) {
			if (!this.seen.has(key)) {
				this.children.delete(key);
				c.dispose();
			}
		}
	}

	dispose() {
		this.disposed = true;
		this.root.instances.delete(this.id);
		for (const c of this.children.values()) c.dispose();
	}

	// Child components are identified by name and call order within the
	// parent, like hooks, or by name and key when rendered with
	// templrx.Keyed.
	child(name, key) {
		let id;
		if (key !== undefined) {
			id = `${name}@${JSON.stringify(key)}`;
			if (this.seen.has(id)) {
				console.error(`templrx: duplicate key ${JSON.stringify(key)} for ${name}; keys must be unique within a component`);
				id = undefined;
			}
		}
		if (id === undefined) {
			const n = this.childCounts.get(name) ?? 0;
			this.childCounts.set(name, n + 1);
			id = `${name}#${n}`;
		}
		this.seen.add(id);
		let c = this.children.get(id);
		if (!c) {
			c = new Instance(this.root, this, `${this.path}/${id}`);
			this.children.set(id, c);
		}
		return c;
	}

	isWithin(other) {
		for (let i = this.parent; i; i = i.parent) if (i === other) return true;
		return false;
	}
}

// State holds the value of one templrx.State or templrx.Persist variable.
// Compiled code reads and writes the variable through .value; writing
// schedules a re-render.
class State {
	#value;
	constructor(value, instance) {
		this.#value = value;
		this.instance = instance;
	}
	get value() {
		return this.#value;
	}
	set value(x) {
		this.#value = x;
		this.instance.root.schedule(this.instance);
	}
}

function currentInstance(what) {
	if (rendering === null || rendering.stack.length === 0) {
		throw new Error(`templrx: ${what} called outside of a component render`);
	}
	return rendering.stack[rendering.stack.length - 1];
}

// state returns the State of the next templrx.State call in the component
// being rendered. Calls are told apart by order, which is why the compiler
// only allows them at the top level of a component.
export function state(init) {
	const inst = currentInstance("templrx.State");
	const i = inst.cursor++;
	if (i >= inst.states.length) inst.states.push(new State(init(), inst));
	return inst.states[i];
}

// persist is state backed by sessionStorage, so the value survives page
// navigation and reloads in the same tab. The in-memory map keeps the same
// State (and so in-place mutations) across navigations without decoding again.
export function persist(init, decode) {
	const inst = currentInstance("templrx.Persist");
	const i = inst.cursor++;
	if (i >= inst.states.length) {
		const key = `${inst.path}@${i}`;
		let s = persisted.get(key);
		if (!s) {
			const stored = readPersisted(key, decode);
			s = new State(stored.found ? stored.value : init(), inst);
			s.storageKey = key;
			persisted.set(key, s);
		}
		s.instance = inst;
		inst.states.push(s);
	}
	const s = inst.states[i];
	rendering.persisted.add(s);
	return s;
}

const storagePrefix = "templrx:persist:";

function readPersisted(key, decode) {
	try {
		const raw = sessionStorage.getItem(storagePrefix + key);
		if (raw === null) return { found: false };
		const value = JSON.parse(raw);
		return { found: true, value: decode ? decode(value) : value };
	} catch {
		return { found: false };
	}
}

// Go maps are JS Maps; JSON has no Map, so they are written as objects and
// turned back into Maps by the decoder the compiler generates.
function writePersisted(s) {
	try {
		const json = JSON.stringify(s.value, (_, v) => (v instanceof Map ? Object.fromEntries(v) : v));
		sessionStorage.setItem(storagePrefix + s.storageKey, json);
	} catch {
		// Storage can be full or blocked; the value still lives in memory.
	}
}

// eventAttrs registers a handler for the current render. Compiled code calls it
// for templrx.OnClick and the other generated event handlers.
export function eventAttrs(type, handler) {
	if (rendering === null) return new Map();
	currentInstance("an event handler").nextHandlers.push({ type, handler });
	rendering.eventTypes.add(type);
	return new Map([[`data-rx-on-${type}`, ""]]);
}

// keyed renders c with a key (templrx.Keyed): the first component c renders
// is identified by the key instead of its position.
export function keyed(key, c) {
	return {
		Render(ctx, w) {
			if (rendering === null) return c.Render(ctx, w);
			rendering.key = key;
			try {
				return c.Render(ctx, w);
			} finally {
				rendering.key = undefined;
			}
		},
	};
}

// propsSnapshot copies props that can be compared with the next render:
// basic values and structs of basic values. Copying catches changes made in
// place. Other props (funcs, slices, maps, nested structs) return null, and
// the component always renders.
function propsSnapshot(props) {
	const out = [];
	for (const p of props) {
		if (p === null || typeof p !== "object") {
			if (typeof p === "function") return null;
			out.push(p);
		} else if (Object.getPrototypeOf(p) === Object.prototype || Object.getPrototypeOf(p) === null) {
			for (const v of Object.values(p)) if (v !== null && (typeof v === "object" || typeof v === "function")) return null;
			out.push({ ...p });
		} else {
			return null;
		}
	}
	return out;
}

function sameProps(a, b) {
	if (a === null || b === null || a.length !== b.length) return false;
	for (let i = 0; i < a.length; i++) {
		const x = a[i];
		const y = b[i];
		if (x === y) continue;
		if (x === null || y === null || typeof x !== "object" || typeof y !== "object") return false;
		const kx = Object.keys(x);
		if (kx.length !== Object.keys(y).length || kx.some((k) => x[k] !== y[k])) return false;
	}
	return true;
}

export function Component(name, props, inner) {
	return {
		Render(ctx, w) {
			const r = rendering;
			if (r === null) throw new Error(`templrx: ${name} rendered outside of a templrx root`);
			const isRoot = r.stack.length === 0;
			const key = r.key;
			r.key = undefined;
			const inst = isRoot ? r.root.instance : r.stack[r.stack.length - 1].child(name, key);
			if (!isRoot) {
				const open = `<templrx-component data-name="${EscapeString(name)}" id="rx-${inst.id}" data-rx-id="${inst.id}"`;
				const snapshot = propsSnapshot(props);
				// A child with the same props as last time, no children, and no
				// state change keeps its DOM: it is not rendered, and morph
				// keeps what is there (see beforeNodeMorphed).
				if (inst.inner !== null && ctx.children == null && !r.dirty.has(inst) && sameProps(inst.props, snapshot)) {
					w.WriteString(`${open} data-rx-skip></templrx-component>`);
					return null;
				}
				inst.props = snapshot;
				inst.patch = null;
				w.WriteString(`${open}>`);
			}
			inst.begin(r, inner, ctx);
			r.stack.push(inst);
			let err;
			try {
				err = inner.Render(ctx, w);
			} finally {
				r.stack.pop();
				inst.end();
			}
			if (err != null) return err;
			if (!isRoot) w.WriteString(`</templrx-component>`);
			return null;
		},
	};
}

export function External(name, _src, hasChildren, names, ...values) {
	return {
		Render(ctx, w) {
			const props = {};
			names.forEach((n, i) => (props[n] = values[i]));
			let attrs = ` data-name="${EscapeString(name)}"`;
			if (rendering !== null) {
				const inst = currentInstance("templrx.External");
				attrs += ` data-rx-ext="${inst.id}.${inst.nextExternals.push(props) - 1}"`;
			}
			if (hasChildren) attrs += " data-children";
			w.WriteString(`<templrx-external${attrs}>`);
			if (hasChildren) {
				const err = GetChildren(ctx).Render(ClearChildren(ctx), w);
				if (err != null) return err;
			}
			w.WriteString("</templrx-external>");
			return null;
		},
	};
}

// ---- roots ----

class Root {
	constructor(el) {
		this.el = el;
		this.name = el.getAttribute("data-name");
		this.definition = components.get(this.name);
		this.instances = new Map(); // id -> Instance
		this.instance = new Instance(this, null, this.name);
		this.dirty = new Set();
		this.changed = new Set(); // dirty because state was assigned
		this.scheduled = false;
		this.alive = true;
		this.setProps(el.getAttribute("data-props"));
		// Events that bubble are handled on the way up, after listeners inside
		// (e.g. an External's), as before. Events that do not bubble (focus,
		// mouseenter, ...) never reach the root that way, so they are caught
		// in the capture phase.
		this.onBubble = (e) => e.bubbles && this.dispatch(e);
		this.onCapture = (e) => !e.bubbles && this.dispatch(e);
		this.listening = new Set();
	}

	// listen starts receiving an event type once a handler for it is rendered.
	listen(types) {
		for (const type of types) {
			if (this.listening.has(type)) continue;
			this.listening.add(type);
			this.el.addEventListener(type, this.onBubble);
			this.el.addEventListener(type, this.onCapture, true);
		}
	}

	setProps(json) {
		this.props = this.definition.decode(JSON.parse(json ?? "[]"));
	}

	destroy() {
		this.alive = false;
		for (const type of this.listening) {
			this.el.removeEventListener(type, this.onBubble);
			this.el.removeEventListener(type, this.onCapture, true);
		}
	}

	// ownerOf returns the instance that rendered el and the element it renders
	// into.
	ownerOf(el) {
		const scope = el.parentElement?.closest("templrx-component");
		if (scope === this.el) return [this.instance, scope];
		return [this.instances.get(Number(scope?.getAttribute("data-rx-id"))), scope];
	}

	// lookup resolves "<instance id>.<index>" to the instance and the index.
	lookup(ref) {
		const dot = ref.indexOf(".");
		const inst = this.instances.get(Number(ref.slice(0, dot)));
		return inst && [inst, Number(ref.slice(dot + 1))];
	}

	// schedule renders inst (the root's instance by default) again. Renders
	// are batched into a macrotask, after the current event has finished
	// dispatching. This lets e.g. Turbo read a form before a submit handler's
	// state change clears it. changed tells a state change apart from a render
	// after a handler (or an External's callback) that may not have changed
	// state; the latter morphs, so that the DOM is realigned with Go state
	// (e.g. after a library moved elements).
	schedule(inst = this.instance, changed = true) {
		if (!this.alive) return;
		this.dirty.add(inst);
		if (changed) this.changed.add(inst);
		if (this.scheduled) return;
		this.scheduled = true;
		setTimeout(() => {
			this.scheduled = false;
			if (this.alive) this.flush();
		}, 0);
	}

	// flush renders the dirty instances. An instance whose ancestor is also
	// dirty is rendered by that ancestor.
	flush() {
		const dirty = new Set(this.dirty);
		this.dirty.clear();
		for (const inst of dirty) if (!this.changed.has(inst)) inst.patch = null;
		this.changed.clear();
		if (dirty.has(this.instance)) return this.render(dirty);
		for (const inst of dirty) {
			if (inst.disposed || [...dirty].some((other) => inst.isWithin(other))) continue;
			const el = this.el.querySelector(`templrx-component[data-rx-id="${inst.id}"]`);
			if (!el || !inst.inner) return this.render(dirty);
			this.renderInto(el, [inst], (w) => inst.inner.Render(inst.ctx, w), inst, dirty);
		}
	}

	// render renders the whole root with its props. Children not in dirty may
	// keep their DOM if their props did not change.
	render(dirty = new Set()) {
		this.dirty.clear();
		this.changed.clear();
		this.renderInto(this.el, [], (w) => this.definition.fn(...this.props).Render(rootContext, w), this.instance, dirty);
	}

	// renderInto renders into el, starting with stack as the component stack,
	// and applies the result to el: by patching the changed values when the
	// markup has the same structure as last time, else by morphing.
	renderInto(el, stack, renderFn, inst, dirty) {
		const buf = new Buffer();
		const prev = rendering;
		rendering = { root: this, stack, dirty, key: undefined, persisted: new Set(), eventTypes: new Set(), rendered: [] };
		const r = rendering;
		let err;
		try {
			if (stack.length > 0) inst.begin(r, inst.inner, inst.ctx);
			err = renderFn(buf);
			if (stack.length > 0) inst.end();
		} finally {
			rendering = prev;
		}
		if (err != null) {
			console.error(`templrx: rendering ${this.name}:`, err.Error ? err.Error() : err);
			return;
		}
		for (const i of r.rendered) i.commit();
		this.listen(r.eventTypes);
		// Saving after each render also catches in-place mutations
		// (e.g. items[i].Done = true) that bypass the State setter.
		for (const s of r.persisted) writePersisted(s);
		// The parts of the ancestors' last renders no longer describe this
		// subtree.
		for (let a = inst.parent; a; a = a.parent) a.patch = null;
		if (!patch(el, inst, buf.parts)) {
			inst.patch = null;
			morph(el, buf.parts.join(""));
			inst.patch = { parts: buf.parts, holes: null };
			// A skipped child whose DOM morph could not keep (it was not where
			// expected) is rendered now.
			for (const missing of el.querySelectorAll("templrx-component[data-rx-skip]")) {
				missing.removeAttribute("data-rx-skip");
				const child = this.instances.get(Number(missing.getAttribute("data-rx-id")));
				if (child?.inner) this.renderInto(missing, [child], (w) => child.inner.Render(child.ctx, w), child, new Set());
			}
		}
		this.syncExternals(el);
	}

	dispatch(e) {
		// Events from inside a slot belong to the server's elements or to the
		// components hydrated there, which hold their own handler ids.
		const target = e.target instanceof Element ? e.target : e.target?.parentElement;
		if (target?.closest("templrx-slot, templrx-component[data-props]") !== this.el) return;
		const attr = `data-rx-on-${e.type}`;
		// Handlers receive the browser's event as is; webapi methods compile
		// to plain property reads and method calls on it. Events that bubble
		// reach the handlers on the way up to the root, like in the DOM.
		for (let node = e.target; node; node = node.parentNode) {
			if (node.nodeType === Node.ELEMENT_NODE && node.hasAttribute(attr)) {
				const [inst, scope] = this.ownerOf(node);
				const h = inst?.handlersOf(node, scope).find((h) => h.type === e.type);
				if (h) {
					h.handler(e);
					// Re-render even if no state changed, so the DOM is realigned
					// with Go state (e.g. after a library moved elements).
					this.schedule(inst, false);
				}
				if (e.cancelBubble) break;
			}
			if (!e.bubbles || node === this.el) break;
		}
	}

	syncExternals(scope) {
		for (const el of scope.querySelectorAll("templrx-external[data-rx-ext]")) {
			if (el.closest("templrx-slot, templrx-component[data-props]") !== this.el) continue;
			const [inst, i] = this.lookup(el.getAttribute("data-rx-ext")) ?? [];
			const props = inst?.externals[i];
			if (props) updateExternal(el, this.callbacksRerender(props, inst));
		}
	}

	// Go functions passed to an External re-render the component that
	// rendered the External after being called from TS.
	callbacksRerender(props, inst) {
		const out = {};
		for (const [k, v] of Object.entries(props)) {
			out[k] =
				typeof v === "function"
					? (...args) => {
							const result = v(...args);
							this.schedule(inst, false);
							return result;
						}
					: v;
		}
		return out;
	}
}

// Idiomorph is called directly rather than through Turbo's morphChildren,
// which dispatches turbo:before-morph-* events for every node it visits. Those
// events are only meant for Turbo's own page and frame morphs, and dispatching
// them took about half of a small update.
function morph(el, html) {
	const template = document.createElement("template");
	template.innerHTML = html;
	removeStaleIds(el, template.content);
	Idiomorph.morph(el, template.content, { morphStyle: "innerHTML", callbacks: { beforeNodeMorphed } });
}

// ---- patching ----

// patch applies a render whose literal HTML is the same as last time by
// changing only the dynamic parts that differ: text and attribute values. This
// skips parsing and morphing, which cost most of a render of a large
// component. It returns false when the render has to be morphed: the
// structure changed, a changed part is not a plain text or attribute value, an
// id changed (morphing moves elements by id), or the DOM is not where the last
// render put it.
function patch(el, inst, parts) {
	const last = inst.patch;
	if (last === null || last.parts.length !== parts.length) return false;
	const old = last.parts;
	for (let i = 0; i < parts.length; i += 2) if (parts[i] !== old[i]) return false;
	const changed = [];
	for (let i = 1; i < parts.length; i += 2) {
		if (parts[i] === old[i]) continue;
		if (old[i - 1].endsWith(' id="') || /(^|\s)id=/.test(parts[i]) || /(^|\s)id=/.test(old[i])) return false;
		changed.push(i);
	}
	if (changed.length > 0) {
		last.holes ??= mapHoles(old);
		const targets = new Set();
		for (const i of changed) {
			const target = last.holes[i];
			if (target === null) return false;
			targets.add(target);
		}
		// A failed target leaves the others applied; the morph that follows
		// then finishes from there.
		for (const target of targets) if (!target.apply(el, old, parts)) return false;
	}
	inst.patch = { parts, holes: last.holes };
	return true;
}

const voidElements = new Set(["area", "base", "br", "col", "embed", "hr", "img", "input", "link", "meta", "source", "track", "wbr"]);
const rawTextElements = new Set(["script", "style", "textarea", "title"]);
const formControls = new Set(["input", "textarea", "select", "option"]);

// mapHoles reads parts (a render) as the browser parses HTML and finds, for
// each dynamic part, the text node or the element whose start tag it is in.
// A part that is neither within one text node nor within one start tag maps
// to null. Nodes are found (and checked against the DOM) when a target is
// applied.
function mapHoles(parts) {
	const holes = new Array(parts.length).fill(null);
	const stack = [{ node: null, count: 0, tag: null }];
	let state = "text"; // text | open | name | attr | dq | sq | end | comment | raw
	let tag = null; // the start tag being read
	let run = null; // the text being read
	let lt = null; // position of the last "<"
	let buf = "";
	let rawName = "";
	const top = () => stack[stack.length - 1];
	const endRun = (at) => {
		if (run === null) return;
		const parent = top();
		run.parent = parent.node;
		run.index = parent.count++;
		run.end = at;
		run = null;
	};

	for (let i = 0; i < parts.length; i++) {
		const s = parts[i];
		const startState = state;
		const startTag = tag;
		let sawTag = false;
		let j = 0;
		while (j < s.length) {
			switch (state) {
				case "text": {
					const k = s.indexOf("<", j);
					if (run === null && k !== j) run = { kind: "text", start: [i, j], parent: null, index: -1, end: null, node: null };
					if (k === -1) {
						j = s.length;
						break;
					}
					endRun([i, k]);
					lt = [i, k];
					state = "open";
					sawTag = true;
					j = k + 1;
					break;
				}
				case "open": {
					const c = s[j++];
					if (c === "/") {
						state = "end";
						buf = "";
					} else if (c === "!") {
						state = "comment";
						buf = "";
					} else {
						const parent = top();
						tag = { kind: "attr", name: c, parent: parent.node, index: parent.count++, start: lt, end: null, node: null };
						state = "name";
					}
					break;
				}
				case "name": {
					const c = s[j];
					if (c === ">" || c === "/" || c === " " || c === "\t" || c === "\n") {
						tag.name = tag.name.toLowerCase();
						state = "attr";
					} else {
						tag.name += c;
						j++;
					}
					break;
				}
				case "attr": {
					const c = s[j++];
					if (c === '"') state = "dq";
					else if (c === "'") state = "sq";
					else if (c === ">") {
						tag.end = [i, j];
						const closed = (j >= 2 ? s[j - 2] : parts[i - 1]?.at(-1)) === "/";
						state = "text";
						if (!voidElements.has(tag.name) && !closed) {
							stack.push({ node: tag, count: 0, tag: tag.name });
							if (rawTextElements.has(tag.name)) {
								state = "raw";
								rawName = tag.name;
								buf = "";
							}
						}
						tag = null;
					}
					break;
				}
				case "dq":
				case "sq": {
					const k = s.indexOf(state === "dq" ? '"' : "'", j);
					if (k === -1) j = s.length;
					else {
						j = k + 1;
						state = "attr";
					}
					break;
				}
				case "end": {
					const k = s.indexOf(">", j);
					buf += s.slice(j, k === -1 ? s.length : k);
					if (k === -1) j = s.length;
					else {
						const name = buf.trim().toLowerCase();
						const at = stack.findLastIndex((f) => f.tag === name);
						if (at > 0) stack.length = at;
						state = "text";
						j = k + 1;
					}
					break;
				}
				case "comment":
				case "raw": {
					buf += s[j++];
					const done = state === "comment" ? buf.endsWith("-->") || (!buf.startsWith("--") && buf.endsWith(">")) : buf.toLowerCase().endsWith(`</${rawName}>`);
					if (done) {
						if (state === "comment" || buf.length > rawName.length + 3) top().count++;
						if (state === "raw") stack.pop();
						state = "text";
					}
					break;
				}
			}
		}
		if (i % 2 === 0) continue;
		// A dynamic part maps to a text node if it stays inside one, and to an
		// element if it stays inside its start tag.
		if (startState === "text" && state === "text" && !sawTag && run !== null) holes[i] = run;
		else if ((startState === "attr" || startState === "dq" || startState === "sq") && startTag !== null && startTag === tag) holes[i] = startTag;
	}
	endRun([parts.length - 1, Infinity]);
	for (let i = 1; i < holes.length; i += 2) {
		const h = holes[i];
		if (h !== null) holes[i] = h.kind === "text" ? textTarget(h) : attrTarget(h);
	}
	return holes;
}

function textTarget(run) {
	return {
		apply(el, old, next) {
			if (run.node === null) {
				const node = nodeOf(el, run);
				if (!(node instanceof Text) || node.data !== decodeEntities(joinRange(old, run.start, run.end))) return false;
				run.node = node;
			}
			const text = decodeEntities(joinRange(next, run.start, run.end));
			// An empty text is no node at all: the structure changed.
			if (text === null || text === "") return false;
			if (run.node.data !== text) run.node.data = text;
			return true;
		},
	};
}

function attrTarget(tag) {
	return {
		apply(el, _old, next) {
			if (tag.node === null) {
				const node = nodeOf(el, tag);
				if (!(node instanceof Element) || node.localName.toLowerCase() !== tag.name) return false;
				tag.node = node;
			}
			return applyAttributes(tag.node, joinRange(next, tag.start, tag.end));
		},
	};
}

// nodeOf finds the node at the position mapHoles recorded (index among its
// parent's child nodes, up to el).
function nodeOf(el, at) {
	if (at.parent === null) return el.childNodes[at.index] ?? null;
	const parent = at.parent.node ?? (at.parent.node = nodeOf(el, at.parent));
	if (!(parent instanceof Element) || parent.localName.toLowerCase() !== at.parent.name) return null;
	return parent.childNodes[at.index] ?? null;
}

// joinRange returns the text of parts from position [part, offset] up to
// [part, offset].
function joinRange(parts, [i0, j0], [i1, j1]) {
	if (i0 === i1) return parts[i0].slice(j0, j1);
	let out = parts[i0].slice(j0);
	for (let i = i0 + 1; i < i1; i++) out += parts[i];
	return out + parts[i1].slice(0, j1);
}

// applyAttributes sets the attributes of el to those of the start tag in
// html, like morphing would. Form controls are morphed instead (their value
// is a property), and so is a change of id, which tells morphing to move the
// element instead.
function applyAttributes(el, html) {
	if (formControls.has(el.localName)) return false;
	const attrs = parseAttributes(html);
	if (attrs === null || (attrs.get("id") ?? null) !== el.getAttribute("id")) return false;
	for (const { name } of [...el.attributes]) if (!attrs.has(name)) el.removeAttribute(name);
	for (const [name, value] of attrs) if (el.getAttribute(name) !== value) el.setAttribute(name, value);
	return true;
}

// parseAttributes reads the attributes of a start tag ("<name ...>").
function parseAttributes(html) {
	const attrs = new Map();
	const re = /\s+([^\s"'>\/=]+)(?:\s*=\s*(?:"([^"]*)"|'([^']*)'|([^\s"'=<>`]+)))?/g;
	const body = html.replace(/^<[^\s>\/]+/, "").replace(/\/?>$/, "");
	let m;
	let end = 0;
	while ((m = re.exec(body)) !== null) {
		const value = decodeEntities(m[2] ?? m[3] ?? m[4] ?? "");
		if (value === null) return null;
		const name = m[1].toLowerCase();
		if (!attrs.has(name)) attrs.set(name, value);
		end = re.lastIndex;
	}
	if (body.slice(end).trim() !== "") return null;
	return attrs;
}

const entities = { amp: "&", lt: "<", gt: ">", quot: '"', apos: "'", nbsp: " " };

// decodeEntities decodes the character references templ writes. It returns
// null for named references it does not know; those are morphed.
function decodeEntities(s) {
	if (!s.includes("&")) return s;
	let unknown = false;
	const out = s.replace(/&(#[0-9]+|#[xX][0-9a-fA-F]+|[a-zA-Z][a-zA-Z0-9]*);/g, (m, ref) => {
		if (ref[0] === "#") return String.fromCodePoint(ref[1] === "x" || ref[1] === "X" ? parseInt(ref.slice(2), 16) : parseInt(ref.slice(1), 10));
		if (ref in entities) return entities[ref];
		unknown = true;
		return m;
	});
	return unknown ? null : out;
}

// Idiomorph never reuses an element whose id is gone from the new content (it
// only matches elements with an id to ones with the same id), but it scans
// past such elements for every new node. Replacing a list of rows with ids
// was O(n²) because of that; removing them first leaves the same result.
// Elements that still contain an id of the new content are kept: idiomorph
// moves those descendants into place.
function removeStaleIds(el, next) {
	const ids = new Set();
	for (const n of next.querySelectorAll("[id]")) ids.add(n.getAttribute("id"));
	const skipped = new Set();
	for (const n of next.querySelectorAll("templrx-component[data-rx-skip]")) skipped.add(n.getAttribute("data-rx-id"));
	for (const old of el.querySelectorAll("[id]")) {
		if (ids.has(old.getAttribute("id")) || !el.contains(old)) continue;
		// Contents of slots, Externals without children, and skipped children
		// are not in the new content but stay.
		const owner = old.parentElement.closest("templrx-slot, templrx-external:not([data-children])");
		if (owner && el.contains(owner)) continue;
		if (skipped.size > 0 && insideSkipped(old, el, skipped)) continue;
		if ([...old.querySelectorAll("[id]")].some((d) => ids.has(d.getAttribute("id")))) continue;
		old.remove();
	}
}

function beforeNodeMorphed(current, next) {
	if (!keepExternalContents(current, next)) return false;
	if (next instanceof Element && next.hasAttribute("data-rx-skip") && current.getAttribute("data-rx-id") === next.getAttribute("data-rx-id")) {
		return false;
	}
	// A re-render usually changes a few nodes of many. The browser compares a
	// subtree natively much faster than idiomorph walks its attributes and
	// children, so equal subtrees are skipped. Form controls are always
	// morphed: their current value is a property that isEqualNode does not
	// compare, and morphing resets it to the rendered value.
	return !(next && current.isEqualNode(next) && !hasFormControl(next));
}

function insideSkipped(node, el, skipped) {
	for (let c = node.parentElement.closest("templrx-component"); c && c !== el; c = c.parentElement.closest("templrx-component")) {
		if (skipped.has(c.getAttribute("data-rx-id"))) return true;
	}
	return false;
}

function hasFormControl(node) {
	return node instanceof Element && (node.matches("input, textarea, select") || node.querySelector("input, textarea, select") !== null);
}

// The contents of an External without children belong to TS and those of a
// slot to the server, so morph leaves them alone and only carries over the
// attributes templrx uses.
function keepExternalContents(current, next) {
	if (next && current instanceof Element && current.localName === "templrx-slot") {
		return false;
	}
	if (next && current instanceof Element && current.localName === "templrx-external" && !current.hasAttribute("data-children")) {
		for (const attr of ["data-name", "data-rx-ext"]) {
			const v = next.getAttribute(attr);
			if (v !== null) current.setAttribute(attr, v);
		}
		return false;
	}
	return true;
}


function hydrate(el) {
	const name = el.getAttribute("data-name");
	if (!components.has(name)) {
		console.error(`templrx: component ${name} is not in the bundle; run templrx generate`);
		return;
	}
	const root = new Root(el);
	roots.set(el, root);
	root.render();
}

// ---- Externals ----

function updateExternal(el, props) {
	const name = el.getAttribute("data-name");
	let m = mountedExternals.get(el);
	if (m && m.name !== name) {
		unmountExternal(el);
		m = undefined;
	}
	if (!m) {
		const setup = externalSetups.get(name);
		if (!setup) {
			console.error(`templrx: External ${name} is not in the bundle; run templrx generate`);
			return;
		}
		m = { name, props: { ...props }, updates: [], unmounts: [] };
		mountedExternals.set(el, m);
		setup(el, m.props, {
			onUpdate: (f) => m.updates.push(f),
			onUnmount: (f) => m.unmounts.push(f),
		});
		return;
	}
	const prev = { ...m.props };
	Object.assign(m.props, props);
	if (propsChanged(prev, m.props)) {
		for (const f of m.updates) f(prev);
	}
}

// Functions are recreated on every render, so they do not count as changes.
function propsChanged(prev, next) {
	return Object.keys(next).some((k) => typeof next[k] !== "function" && !equal(prev[k], next[k]));
}

function unmountExternal(el) {
	const m = mountedExternals.get(el);
	if (!m) return;
	mountedExternals.delete(el);
	for (const f of m.unmounts) f();
}

// ---- custom elements ----

class ComponentElement extends HTMLElement {
	connectedCallback() {
		// Nested components are rendered by their root, unless a slot
		// separates them from it.
		if (this.parentElement?.closest("templrx-component, templrx-slot")?.localName === "templrx-component") return;
		if (roots.has(this) || !this.hasAttribute("data-props")) return;
		hydrate(this);
	}

	disconnectedCallback() {
		// Morphing may move an element (disconnect, then connect), so wait.
		queueMicrotask(() => {
			if (this.isConnected) return;
			roots.get(this)?.destroy();
			roots.delete(this);
		});
	}
}

class ExternalElement extends HTMLElement {
	connectedCallback() {
		// Inside a component, the root mounts it after rendering.
		if (this.closest("templrx-component, templrx-slot")?.localName === "templrx-component") return;
		if (mountedExternals.has(this)) return;
		updateExternal(this, JSON.parse(this.getAttribute("data-props") ?? "{}"));
	}

	disconnectedCallback() {
		queueMicrotask(() => {
			if (!this.isConnected) unmountExternal(this);
		});
	}
}

// ---- Turbo integration ----

// When Turbo morphs the page (e.g. a form redirecting back to the same URL),
// components that are still there keep their state: instead of letting Turbo
// morph them, they re-render with the new props from the server.
document.addEventListener("turbo:before-morph-element", (e) => {
	const el = e.target;
	const next = e.detail.newElement;
	if (!next) return;

	const root = roots.get(el);
	if (root) {
		if (next.getAttribute("data-name") !== root.name) return;
		e.preventDefault();
		const props = next.getAttribute("data-props");
		if (props !== el.getAttribute("data-props")) {
			el.setAttribute("data-props", props);
			root.setProps(props);
		}
		root.render();
		// A page refresh also brings new slot contents; Rerender does not.
		for (const nextSlot of next.querySelectorAll("templrx-slot[id]:not([data-rx-keep])")) {
			const slot = el.querySelector(`templrx-slot[id="${CSS.escape(nextSlot.id)}"]`);
			if (slot) morphChildren(slot, nextSlot);
		}
		return;
	}

	const m = mountedExternals.get(el);
	if (m && el.closest("templrx-component, templrx-slot")?.localName !== "templrx-component") {
		const props = JSON.parse(next.getAttribute("data-props") ?? "{}");
		if (!el.hasAttribute("data-children")) e.preventDefault();
		updateExternal(el, props);
	}
});

// Turbo may morph a root into a different component; start it over.
document.addEventListener("turbo:morph", () => {
	for (const el of document.querySelectorAll("templrx-component[data-props]")) {
		const root = roots.get(el);
		if (root && root.name !== el.getAttribute("data-name")) {
			root.destroy();
			roots.delete(el);
			hydrate(el);
		}
	}
});

// defineElements makes the browser treat <templrx-component> and
// <templrx-external> as templrx elements: those already in the page hydrate
// now, and ones added later (Turbo, slots) as they are inserted. Generated code
// calls it after registering every component.
export function defineElements() {
	if (!customElements.get("templrx-component")) {
		customElements.define("templrx-component", ComponentElement);
		customElements.define("templrx-external", ExternalElement);
	}
}
