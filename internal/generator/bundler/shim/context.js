// Shim of package context for compiled components.

export function Background() {
	return { Err: () => null, Value: () => null };
}
