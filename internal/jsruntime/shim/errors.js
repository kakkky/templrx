// Shim of package errors for compiled components.

import { newError } from "templrx:builtin";

export function New(msg) {
	return newError(msg);
}

export function Is(err, target) {
	return err === target;
}
