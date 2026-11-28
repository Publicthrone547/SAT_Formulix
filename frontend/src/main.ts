import { createApp } from "vue";
import App from "./App.vue";
import "@fontsource-variable/archivo/wdth.css";
import "katex/dist/katex.min.css";
import "./style.css";

import { installErrorReports } from "./diag";

installErrorReports();
createApp(App).mount("#app");
