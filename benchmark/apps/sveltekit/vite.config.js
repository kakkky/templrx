import adapter from "@sveltejs/adapter-node";
import { sveltekit } from "@sveltejs/kit/vite";

// Everything generated goes to dist/, which is ignored like the other apps' dist/.
export default {
	plugins: [
		sveltekit({
			adapter: adapter({ out: "dist/build", precompress: false }),
			outDir: "dist/kit",
			onwarn: (w, handler) => !w.code.startsWith("a11y") && handler(w),
		}),
	],
	logLevel: "warn",
};
