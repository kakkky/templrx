import { createSSRApp } from "vue";
import { renderToString } from "@vue/server-renderer";
import Table from "./Table.vue";

export const render = (rows) => renderToString(createSSRApp(Table, { rows }));
