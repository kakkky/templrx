// templrx client-side runtime.
//
// templrx components compiled from Go render to an HTML string. The runtime
// morphs the string into the DOM (with the idiomorph bundled in Turbo),
// dispatches events to the Go closures, and drives the lifecycle of external
// components.
//
// User TypeScript imports this module as "templrx".

import { Idiomorph, morphChildren, StreamActions } from "templrx:turbo";
import { EscapeString } from "templrx:shim/templ";
import { equal } from "templrx:builtin";


const components = new Map(); // name -> { fn, decode }
const externalSetups = new Map(); // name -> setup
const persisted = new Map(); // key -> State
const roots = new WeakMap(); // <templrx-component> -> Root
const mountedExternals = new WeakMap(); // <templrx-external-component> -> Mounted

// ---- public API ----

/**
 * Declares the TypeScript implementation of an external component.
 *
 * The setup function runs once when the external component appears on screen
 * (mount).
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
// its last render registered (handlers, external components). A nested instance renders
// into <templrx-component id="rx-<id>" data-rx-id="<id>">, so it can render
// again on its own when only its state changed, and idiomorph matches it by id
// when its parent renders again. External components are addressed as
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
			if (node.parentElement.closest("templrx-component, templrx-slot, templrx-external-component") !== scope) continue;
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

// State holds the value of one templrx.State or templrx.PersistedState
// variable.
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

// persistedState is state backed by localStorage under key, so the value
// survives navigation, reloads, and closing the tab. The in-memory map keeps
// the same State (and so in-place mutations) across navigations without
// decoding again.
export function persistedState(key, init, decode) {
	const inst = currentInstance("templrx.PersistedState");
	const i = inst.cursor++;
	if (i >= inst.states.length) {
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

const storagePrefix = "templrx:";

function readPersisted(key, decode) {
	try {
		const raw = localStorage.getItem(storagePrefix + key);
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
		localStorage.setItem(storagePrefix + s.storageKey, json);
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

// ExternalComponent renders the empty element of an external component. Its
// TypeScript implementation is mounted on the element after the render and
// makes the contents. props is the map[string]any written by binder, a Map
// here, and the implementation receives it as a plain object.
export function ExternalComponent(name, _src, props) {
	return {
		Render(ctx, w) {
			const p = props instanceof Map ? Object.fromEntries(props) : { ...props };
			let attrs = ` data-name="${EscapeString(name)}"`;
			if (rendering !== null) {
				const inst = currentInstance("an external component");
				attrs += ` data-rx-ext="${inst.id}.${inst.nextExternals.push(p) - 1}"`;
			}
			w.WriteString(`<templrx-external-component${attrs}></templrx-external-component>`);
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
		this.hydrating = false; // during the first render, of the server's markup
		this.scheduled = false;
		this.alive = true;
		this.setProps(el.getAttribute("data-props"));
		// Events that bubble are handled on the way up, after listeners inside
		// (e.g. an external component's), as before. Events that do not bubble (focus,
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
	// after a handler (or a callback from an external component) that may not
	// have changed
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
			const html = buf.parts.join("");
			// When hydrating, the server usually rendered exactly this: then
			// there is nothing to parse or morph.
			if (!(this.hydrating && el.innerHTML === html)) morph(el, html);
			inst.patch = { parts: buf.parts, markup: null };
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
		// Handlers receive the browser's event; webapi methods compile to plain
		// property reads and method calls on it. Events that bubble reach the
		// handlers on the way up to the root, like in the DOM.
		for (let node = e.target; node; node = node.parentNode) {
			if (node.nodeType === Node.ELEMENT_NODE && node.hasAttribute(attr)) {
				const [inst, scope] = this.ownerOf(node);
				const h = inst?.handlersOf(node, scope).find((h) => h.type === e.type);
				if (h) {
					// The listener is on the root, so the browser's currentTarget is
					// the root. Handlers see the element they are on, as in Go.
					Object.defineProperty(e, "currentTarget", { configurable: true, get: () => node });
					try {
						h.handler(e);
					} finally {
						delete e.currentTarget;
					}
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
		for (const el of scope.querySelectorAll("templrx-external-component[data-rx-ext]")) {
			if (el.closest("templrx-slot, templrx-component[data-props]") !== this.el) continue;
			const [inst, i] = this.lookup(el.getAttribute("data-rx-ext")) ?? [];
			const props = inst?.externals[i];
			if (props) updateExternal(el, this.callbacksRerender(props, inst));
		}
	}

	// Go functions passed to an external component re-render the templrx
	// component that rendered it after being called from TypeScript.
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

// patch applies a render to the DOM without parsing and morphing all of it,
// which cost most of a render of a large component. When the render has the
// same literal HTML as the last one, only dynamic parts can differ, and the
// changed text and attribute values are written into the DOM (see setValues).
// When the structure changed, only the nodes in the changed range are
// replaced (see splice). It returns false when the render has to be morphed.
function patch(el, inst, parts) {
	const last = inst.patch;
	if (last === null) return false;
	const old = last.parts;
	let same = old.length === parts.length;
	for (let i = 0; same && i < parts.length; i += 2) same = parts[i] === old[i];
	if (same) {
		const done = setValues(el, last, parts);
		if (done) {
			inst.patch = { parts, markup: last.markup };
			return true;
		}
		// After a partial write the DOM no longer shows old; morph.
		if (done === false) return false;
		// Most values changed (e.g. every row replaced): there is little to
		// keep, and morphing does not need to read the last render.
		let changed = 0;
		for (let i = 1; i < parts.length; i += 2) if (parts[i] !== old[i]) changed++;
		if (changed * 4 > parts.length / 2) return false;
	}
	// A render much smaller than the last one (e.g. a list cleared) is
	// cheaper to morph than to read the last one.
	if (parts.length * 2 < old.length) return false;
	if (!splice(el, last, parts)) return false;
	inst.patch = { parts, markup: null };
	return true;
}

// setValues writes the changed dynamic parts of parts into the DOM. It
// returns null without writing if an id changed (elements move by id instead)
// or a changed part is not a plain text or attribute value, and false if a
// write failed because the DOM is not where the last render put it.
function setValues(el, last, parts) {
	const old = last.parts;
	const changed = [];
	for (let i = 1; i < parts.length; i += 2) {
		if (parts[i] === old[i]) continue;
		if (old[i - 1].endsWith(' id="') || /(^|\s)id=/.test(parts[i]) || /(^|\s)id=/.test(old[i])) return null;
		changed.push(i);
	}
	if (changed.length === 0) return true;
	last.markup ??= readMarkup(old);
	last.markup.scanTo(changed[changed.length - 1]);
	const targets = new Set();
	for (const i of changed) {
		const hole = last.markup.holes[i];
		if (hole === null) return null;
		targets.add((hole.target ??= hole.kind === "text" ? textTarget(hole) : attrTarget(hole)));
	}
	// A failed target leaves the others applied; the morph that follows then
	// finishes from there.
	for (const target of targets) if (!target.apply(el, old, parts)) return false;
	return true;
}

// splice applies a render whose structure changed (rows added, removed, or
// reordered). The parts both renders start and end with are the same; only
// the children of the innermost element that holds the rest are compared,
// with the new HTML of that range (see reconcile).
function splice(el, last, parts) {
	const old = last.parts;
	if ((old.length - parts.length) % 2 !== 0) return false;
	const n = Math.min(old.length, parts.length);
	let p = 0;
	while (p < n && old[p] === parts[p]) p++;
	let q = 0;
	while (q < n - p && old[old.length - 1 - q] === parts[parts.length - 1 - q]) q++;
	last.markup ??= readMarkup(old);
	const m = last.markup;
	const from = m.offset(p, 0); // where the renders start to differ, in old
	const to = m.offset(old.length - q, 0); // where they agree again, in old
	const delta = parts.reduce((a, x) => a + x.length, 0) - m.length;

	// The last render is read only as far as needed. The innermost element
	// open at both from and to holds the range.
	m.scanTo(old.length - q - 1);
	let box = m.root;
	for (const node of m.open()) {
		if (node.tagEnd > from) break;
		box = node;
	}
	// Read on until the children of box that overlap the range are complete:
	// a child starts after the range, or box ends.
	while (!m.done() && box.closeStart === Infinity && !(box.children.at(-1)?.startAbs >= to)) m.scanTo(m.next());
	const boxNode = box === m.root ? el : nodeOf(el, box);
	if (!(boxNode instanceof Element)) return false;
	// Its children that overlap [from, to), or the position to insert at.
	let i = box.children.findIndex((c) => c.endAbs > from);
	if (i === -1) i = box.children.length;
	let j = i;
	while (j < box.children.length && box.children[j].startAbs < to) j++;
	if (j > i && box.children[j - 1].endAbs === Infinity) return false;
	const lo = i < j ? Math.min(from, box.children[i].startAbs) : from;
	const hi = i < j ? Math.max(to, box.children[j - 1].endAbs) : to;
	const html = parts.join("").slice(lo, hi + delta);
	if (html.includes("data-rx-skip")) return false;

	// The DOM must be where the last render put it: check the replaced nodes
	// and the one before them.
	const childNodes = boxNode.childNodes;
	for (let k = Math.max(0, i - 1); k < j; k++) if (!sameKind(childNodes[k], box.children[k])) return false;
	const oldNodes = [...childNodes].slice(i, j);
	const template = document.createElement("template");
	template.innerHTML = html;
	reconcile(boxNode, oldNodes, [...template.content.childNodes], boxNode.childNodes[j] ?? null);
	return true;
}

function sameKind(node, want) {
	if (!node) return false;
	if (want.kind === "element") return node instanceof Element && node.localName.toLowerCase() === want.name;
	return want.kind === "text" ? node instanceof Text : node instanceof Comment;
}

// reconcile makes oldNodes (children of parent, before after) into newNodes,
// keeping the old nodes that correspond: equal nodes as they are, nodes with
// the same id or (without ids) the next ones with the same tag updated in
// place. Like morphing, it leaves the contents of slots and external
// components alone and morphs form controls (their value is a property).
function reconcile(parent, oldNodes, newNodes, after) {
	const same = (a, b) => a.isEqualNode(b) && !hasFormControl(b);
	let a = 0;
	while (a < oldNodes.length && a < newNodes.length && same(oldNodes[a], newNodes[a])) a++;
	let b = 0;
	while (b < oldNodes.length - a && b < newNodes.length - a && same(oldNodes[oldNodes.length - 1 - b], newNodes[newNodes.length - 1 - b])) b++;
	const oldMid = oldNodes.slice(a, oldNodes.length - b);
	const newMid = newNodes.slice(a, newNodes.length - b);
	if (b > 0) after = oldNodes[oldNodes.length - b];

	const byId = new Map();
	for (const o of oldMid) if (o instanceof Element && o.id) byId.set(o.id, o);
	const used = new Set();
	let cursor = 0; // the next old node to pair by tag
	const place = newMid.map((nn) => {
		let o;
		if (nn instanceof Element && nn.id) o = byId.get(nn.id);
		else {
			while (cursor < oldMid.length && (used.has(oldMid[cursor]) || (oldMid[cursor] instanceof Element && oldMid[cursor].id))) cursor++;
			const c = oldMid[cursor];
			if (c && c.nodeType === nn.nodeType && (!(c instanceof Element) || c.localName === nn.localName)) o = c;
		}
		if (!o || used.has(o)) return nn;
		used.add(o);
		if (!same(o, nn)) update(o, nn);
		return o;
	});
	for (const o of oldMid) if (!used.has(o)) o.remove();
	// Old nodes in increasing old order stay where they are; the others are
	// moved or inserted, from the end so that each goes before a node already
	// in place.
	const oldIndex = new Map(oldMid.map((o, k) => [o, k]));
	const stay = longestIncreasing(place.map((node) => oldIndex.get(node) ?? -1));
	let next = after;
	for (let k = place.length - 1; k >= 0; k--) {
		if (!stay.has(k)) parent.insertBefore(place[k], next);
		next = place[k];
	}
}

// update makes the node o like nn (same type and tag).
function update(o, nn) {
	if (!(o instanceof Element)) {
		if (o.data !== nn.data) o.data = nn.data;
		return;
	}
	if (formControls.has(o.localName) || hasFormControl(o)) {
		Idiomorph.morph(o, nn, { morphStyle: "outerHTML", callbacks: { beforeNodeMorphed } });
		return;
	}
	if (!keepExternalContents(o, nn)) return;
	for (const { name } of [...o.attributes]) if (!nn.hasAttribute(name)) o.removeAttribute(name);
	for (const { name, value } of nn.attributes) if (o.getAttribute(name) !== value) o.setAttribute(name, value);
	reconcile(o, [...o.childNodes], [...nn.childNodes], null);
}

// longestIncreasing returns the positions of a longest increasing
// subsequence of xs, ignoring negative values.
function longestIncreasing(xs) {
	const tails = []; // positions in xs
	const prev = new Array(xs.length);
	for (let k = 0; k < xs.length; k++) {
		if (xs[k] < 0) continue;
		let lo = 0;
		let hi = tails.length;
		while (lo < hi) {
			const mid = (lo + hi) >> 1;
			if (xs[tails[mid]] < xs[k]) lo = mid + 1;
			else hi = mid;
		}
		prev[k] = lo > 0 ? tails[lo - 1] : -1;
		tails[lo] = k;
	}
	const out = new Set();
	for (let k = tails.length > 0 ? tails[tails.length - 1] : -1; k >= 0; k = prev[k]) out.add(k);
	return out;
}

const tagName = /[^\s\/>]*/y;
const voidElements = new Set(["area", "base", "br", "col", "embed", "hr", "img", "input", "link", "meta", "source", "track", "wbr"]);
const rawTextElements = new Set(["script", "style", "textarea", "title"]);
const formControls = new Set(["input", "textarea", "select", "option"]);

// readMarkup reads parts (a render) as the browser parses HTML, as far as
// scanTo asks. It gives the tree of nodes with their offsets in the joined
// parts, and for each dynamic part (holes) the text node or element whose
// start tag it is in, or null if it is in neither alone. Nodes are found in
// the DOM (and checked) when used.
function readMarkup(parts) {
	const sums = new Array(parts.length + 1);
	sums[0] = 0;
	for (let i = 0; i < parts.length; i++) sums[i + 1] = sums[i] + parts[i].length;
	const offset = (i, j) => (i >= parts.length ? sums[parts.length] : sums[i] + Math.min(j, parts[i].length));

	const holes = new Array(parts.length).fill(null);
	const root = { kind: "root", children: [] };
	const stack = [{ node: root, tag: null }];
	let state = "text"; // text | open | name | attr | dq | sq | end | comment | raw
	let tag = null; // the start tag being read
	let run = null; // the text being read
	let lt = null; // position of the last "<"
	let buf = "";
	let rawName = "";
	let rawStart = 0;
	const top = () => stack[stack.length - 1].node;
	const add = (node) => {
		const parent = top();
		node.parent = parent;
		node.index = parent.children.length;
		parent.children.push(node);
	};
	const endRun = (at) => {
		if (run === null) return;
		run.end = at;
		run.endAbs = offset(at[0], at[1]);
		add(run);
		run = null;
	};

	const step = (i) => {
		const s = parts[i];
		const startState = state;
		const startTag = tag;
		let sawTag = false;
		let j = 0;
		while (j < s.length) {
			switch (state) {
				case "text": {
					const k = s.indexOf("<", j);
					if (run === null && k !== j) run = { kind: "text", start: [i, j], startAbs: offset(i, j), parent: null, index: -1, end: null, node: null };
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
						tag = { kind: "element", name: c, parent: null, index: -1, start: lt, startAbs: offset(lt[0], lt[1]), tagEnd: 0, closeStart: Infinity, endAbs: Infinity, children: [], node: null };
						add(tag);
						state = "name";
					}
					break;
				}
				case "name": {
					tagName.lastIndex = j;
					const name = tagName.exec(s)[0];
					tag.name += name;
					j += name.length;
					if (j < s.length) {
						tag.name = tag.name.toLowerCase();
						state = "attr";
					}
					break;
				}
				case "attr": {
					const c = s[j++];
					if (c === '"') state = "dq";
					else if (c === "'") state = "sq";
					else if (c === ">") {
						tag.tagEndPos = [i, j];
						tag.tagEnd = offset(i, j);
						const closed = (j >= 2 ? s[j - 2] : parts[i - 1]?.at(-1)) === "/";
						state = "text";
						if (voidElements.has(tag.name) || closed) {
							tag.closeStart = tag.endAbs = tag.tagEnd;
						} else {
							stack.push({ node: tag, tag: tag.name });
							if (rawTextElements.has(tag.name)) {
								state = "raw";
								rawName = tag.name;
								rawStart = tag.tagEnd;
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
						if (at > 0) {
							const closeStart = offset(lt[0], lt[1]);
							const end = offset(i, k + 1);
							for (const f of stack.splice(at)) {
								f.node.closeStart = closeStart;
								f.node.endAbs = end;
							}
						}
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
						const end = offset(i, j);
						if (state === "comment") add({ kind: "comment", startAbs: offset(lt[0], lt[1]), endAbs: end, parent: null, index: -1 });
						else {
							const el = stack.pop().node;
							const closeStart = end - rawName.length - 3;
							if (closeStart > rawStart) el.children.push({ kind: "text", startAbs: rawStart, endAbs: closeStart, parent: el, index: 0 });
							el.closeStart = closeStart;
							el.endAbs = end;
						}
						state = "text";
					}
					break;
				}
			}
		}
		if (i % 2 === 0) return;
		// A dynamic part maps to a text node if it stays inside one, and to an
		// element if it stays inside its start tag.
		if (startState === "text" && state === "text" && !sawTag && run !== null) holes[i] = run;
		else if ((startState === "attr" || startState === "dq" || startState === "sq") && startTag !== null && startTag === tag) holes[i] = startTag;
	};

	let next = 0; // the next part to read
	return {
		holes,
		root,
		offset,
		length: sums[parts.length],
		// scanTo reads up to and including part limit, and on to the end of
		// the text or tag it is in, so that the nodes read so far are complete.
		scanTo(limit) {
			while ((next <= limit || run !== null || state !== "text") && next < parts.length) step(next++);
			if (next === parts.length && run !== null) endRun([parts.length - 1, Infinity]);
		},
		next: () => next,
		done: () => next === parts.length,
		// open returns the elements open where reading stopped, outermost first.
		open: () => stack.slice(1).map((f) => f.node),
	};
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
			if (text === "") return false;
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
			return applyAttributes(tag.node, joinRange(next, tag.start, tag.tagEndPos));
		},
	};
}

// nodeOf finds the node readMarkup recorded (index among its parent's child
// nodes, up to el).
function nodeOf(el, at) {
	if (at.parent.kind === "root") return el.childNodes[at.index] ?? null;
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
		const name = m[1].toLowerCase();
		if (!attrs.has(name)) attrs.set(name, value);
		end = re.lastIndex;
	}
	if (body.slice(end).trim() !== "") return null;
	return attrs;
}

// decodeEntities decodes character references the way the HTML parser does
// in text and attribute values, by letting the browser parse them.
const decoder = document.createElement("textarea");
function decodeEntities(s) {
	if (!s.includes("&")) return s;
	decoder.innerHTML = s;
	return decoder.value;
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
		// Contents of slots, external components, and skipped children are not
		// in the new content but stay.
		const owner = old.parentElement.closest("templrx-slot, templrx-external-component");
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

// The contents of an external component belong to TypeScript and those of a
// slot to the server, so morph leaves them alone and only carries over the
// attributes templrx uses.
function keepExternalContents(current, next) {
	if (next && current instanceof Element && current.localName === "templrx-slot") {
		return false;
	}
	if (next && current instanceof Element && current.localName === "templrx-external-component") {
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
	root.hydrating = true;
	root.render();
	root.hydrating = false;
}

// ---- external components ----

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
			console.error(`templrx: external component ${name} is not in the bundle; run templrx generate`);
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
		// Inside a templrx component, the root mounts it after rendering.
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
		// A page refresh also brings new slot contents.
		for (const nextSlot of next.querySelectorAll("templrx-slot[id]")) {
			const slot = el.querySelector(`templrx-slot[id="${CSS.escape(nextSlot.id)}"]`);
			if (slot) morphChildren(slot, nextSlot);
		}
		return;
	}

	const m = mountedExternals.get(el);
	if (m && el.closest("templrx-component, templrx-slot")?.localName !== "templrx-component") {
		e.preventDefault();
		updateExternal(el, JSON.parse(next.getAttribute("data-props") ?? "{}"));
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

// templrx.Rerender sends a rerender action with the element of the templrx
// component (its name and props, without contents) and the roots of it as
// targets. Each root re-renders with the new props and keeps its state; the
// contents of its slots stay as they are.
StreamActions.rerender = function () {
	const next = this.templateContent.querySelector("templrx-component");
	if (!next) return;
	const props = next.getAttribute("data-props");
	for (const el of this.targetElements) {
		const root = roots.get(el);
		if (!root || root.name !== next.getAttribute("data-name")) continue;
		if (props !== el.getAttribute("data-props")) {
			el.setAttribute("data-props", props);
			root.setProps(props);
		}
		root.render();
	}
};

// defineElements makes the browser treat <templrx-component> and
// <templrx-external-component> as templrx elements: those already in the page hydrate
// now, and ones added later (Turbo, slots) as they are inserted. Generated code
// calls it after registering every component.
export function defineElements() {
	if (!customElements.get("templrx-component")) {
		customElements.define("templrx-component", ComponentElement);
		customElements.define("templrx-external-component", ExternalElement);
	}
}
