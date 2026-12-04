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

class Buffer {
	s = "";
	WriteString(x) {
		this.s += x;
		return [x.length, null];
	}
	Write(b) {
		this.s += new TextDecoder().decode(new Uint8Array(b));
		return [b.length, null];
	}
}

const rootContext = { Err: () => null, Value: () => null, children: null };

class Instance {
	constructor(root, path) {
		this.root = root;
		this.path = path;
		this.states = [];
		this.children = new Map();
		this.cursor = 0;
		this.childCounts = new Map();
		this.seen = new Set();
	}

	begin() {
		this.cursor = 0;
		this.childCounts = new Map();
		this.seen = new Set();
	}

	end() {
		for (const key of this.children.keys()) {
			if (!this.seen.has(key)) this.children.delete(key);
		}
	}

	// Child components are identified by name and call order within the
	// parent, like hooks. TODO: keys for lists.
	child(name) {
		const n = this.childCounts.get(name) ?? 0;
		this.childCounts.set(name, n + 1);
		const key = `${name}#${n}`;
		this.seen.add(key);
		let c = this.children.get(key);
		if (!c) {
			c = new Instance(this.root, `${this.path}/${key}`);
			this.children.set(key, c);
		}
		return c;
	}
}

// State holds the value of one templrx.State or templrx.Persist variable.
// Compiled code reads and writes the variable through .value; writing
// schedules a re-render.
class State {
	#value;
	constructor(value, root) {
		this.#value = value;
		this.root = root;
	}
	get value() {
		return this.#value;
	}
	set value(x) {
		this.#value = x;
		this.root.schedule();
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
	if (i >= inst.states.length) inst.states.push(new State(init(), inst.root));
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
			s = new State(stored.found ? stored.value : init(), inst.root);
			s.storageKey = key;
			persisted.set(key, s);
		}
		s.root = inst.root;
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
	const id = rendering.handlers.push(handler) - 1;
	rendering.eventTypes.add(type);
	return new Map([[`data-rx-on-${type}`, String(id)]]);
}

export function Component(name, _props, inner) {
	return {
		Render(ctx, w) {
			const r = rendering;
			if (r === null) throw new Error(`templrx: ${name} rendered outside of a templrx root`);
			const isRoot = r.stack.length === 0;
			const inst = isRoot ? r.root.instance : r.stack[r.stack.length - 1].child(name);
			if (!isRoot) w.WriteString(`<templrx-component data-name="${EscapeString(name)}">`);
			inst.begin();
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
			if (rendering !== null) attrs += ` data-rx-ext="${rendering.externals.push(props) - 1}"`;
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
		this.instance = new Instance(this, this.name);
		this.handlers = [];
		this.externalProps = [];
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

	// Renders are batched into a macrotask, after the current event has
	// finished dispatching. This lets e.g. Turbo read a form before a submit
	// handler's state change clears it.
	schedule() {
		if (this.scheduled || !this.alive) return;
		this.scheduled = true;
		setTimeout(() => {
			this.scheduled = false;
			if (this.alive) this.render();
		}, 0);
	}

	render() {
		const buf = new Buffer();
		const prev = rendering;
		rendering = { root: this, stack: [], handlers: [], externals: [], persisted: new Set(), eventTypes: new Set() };
		const r = rendering;
		let err;
		try {
			err = this.definition.fn(...this.props).Render(rootContext, buf);
		} finally {
			rendering = prev;
		}
		if (err != null) {
			console.error(`templrx: rendering ${this.name}:`, err.Error ? err.Error() : err);
			return;
		}
		this.handlers = r.handlers;
		this.externalProps = r.externals;
		this.listen(r.eventTypes);
		// Saving after each render also catches in-place mutations
		// (e.g. items[i].Done = true) that bypass the State setter.
		for (const s of r.persisted) writePersisted(s);
		morph(this.el, buf.s);
		this.syncExternals();
	}

	dispatch(e) {
		// Events from inside a slot belong to the server's elements or to the
		// components hydrated there, which hold their own handler ids.
		const target = e.target instanceof Element ? e.target : e.target?.parentElement;
		if (target?.closest("templrx-slot, templrx-component[data-props]") !== this.el) return;
		const attr = `data-rx-on-${e.type}`;
		let handled = false;
		// Handlers receive the browser's event as is; webapi methods compile
		// to plain property reads and method calls on it. Events that bubble
		// reach the handlers on the way up to the root, like in the DOM.
		for (let node = e.target; node; node = node.parentNode) {
			if (node.nodeType === Node.ELEMENT_NODE && node.hasAttribute(attr)) {
				const handler = this.handlers[Number(node.getAttribute(attr))];
				if (handler) {
					handler(e);
					handled = true;
				}
				if (e.cancelBubble) break;
			}
			if (!e.bubbles || node === this.el) break;
		}
		// Re-render even if no state changed, so the DOM is realigned with
		// Go state (e.g. after a library moved elements).
		if (handled) this.schedule();
	}

	syncExternals() {
		for (const el of this.el.querySelectorAll("templrx-external[data-rx-ext]")) {
			if (el.closest("templrx-slot, templrx-component[data-props]") !== this.el) continue;
			const props = this.externalProps[Number(el.getAttribute("data-rx-ext"))];
			if (props) updateExternal(el, this.callbacksRerender(props));
		}
	}

	// Go functions passed to an External re-render the root after being
	// called from TS.
	callbacksRerender(props) {
		const out = {};
		for (const [k, v] of Object.entries(props)) {
			out[k] =
				typeof v === "function"
					? (...args) => {
							const result = v(...args);
							this.schedule();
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
	Idiomorph.morph(el, template.content, { morphStyle: "innerHTML", callbacks: { beforeNodeMorphed: keepExternalContents } });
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
	for (const old of el.querySelectorAll("[id]")) {
		if (ids.has(old.getAttribute("id")) || !el.contains(old)) continue;
		const owner = old.parentElement.closest("templrx-slot, templrx-external:not([data-children])");
		if (owner && el.contains(owner)) continue;
		if ([...old.querySelectorAll("[id]")].some((d) => ids.has(d.getAttribute("id")))) continue;
		old.remove();
	}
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
