import { defineConfig, type Plugin } from "vite";
import vue from "@vitejs/plugin-vue";
import wails from "@wailsio/runtime/plugins/vite";
import { fileURLToPath } from "node:url";

// Strict Content-Security-Policy for production builds: only local assets,
// no remote origins, no eval. (Dev builds skip it so Vite's HMR works.)
function csp(): Plugin {
  return {
    name: "formulix-csp",
    apply: "build",
    transformIndexHtml(html) {
      const policy = [
        "default-src 'self'",
        "script-src 'self'",
        "style-src 'self' 'unsafe-inline'",
        "img-src 'self' data: blob:",
        "font-src 'self'",
        "connect-src 'self'",
        "object-src 'none'",
        "base-uri 'none'",
        "form-action 'none'",
        "frame-ancestors 'none'",
      ].join("; ");
      return html.replace("<head>", `<head>\n    <meta http-equiv="Content-Security-Policy" content="${policy}">`);
    },
  };
}

const root = fileURLToPath(new URL("..", import.meta.url));

export default defineConfig({
  server: {
    host: "127.0.0.1",
    port: Number(process.env.WAILS_VITE_PORT) || 9247,
    strictPort: true,
    // The mock reads the compiled deck from internal/deck.
    fs: { allow: [root] },
  },
  plugins: [vue(), wails("./bindings"), csp()],
  build: { target: "safari16", sourcemap: false, chunkSizeWarningLimit: 900 },
  test: { environment: "happy-dom", passWithNoTests: true },
} as any);
