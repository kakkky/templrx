import adapter from "@sveltejs/adapter-node";

// Everything generated goes to dist/, which is ignored like the other apps' dist/.
export default {
	kit: {
		adapter: adapter({ out: "dist/build", precompress: false }),
		outDir: "dist/kit",
	},
	onwarn: (w, handler) => !w.code.startsWith("a11y") && handler(w),
};
