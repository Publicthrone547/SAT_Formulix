import { defineConfig, type Plugin } from "vite";
import vue from "@vitejs/plugin-vue";
import wails from "@wailsio/runtime/plugins/vite";
import { existsSync, readFileSync } from "node:fs";
import { homedir } from "node:os";
import { join } from "node:path";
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

// The mock shows the owner's own practice tasks when they are there.
function mockTasks(): Plugin {
  const file = join(process.env.FORMULIX_DATA ?? join(homedir(), "Library", "Application Support", "Formulix"), "tasks.json");
  return {
    name: "formulix-mock-tasks",
    apply: "serve",
    configureServer(server) {
      server.middlewares.use("/mock-tasks.json", (_req, res) => {
        if (!existsSync(file)) res.statusCode = 404;
        res.setHeader("Content-Type", "application/json");
        res.end(existsSync(file) ? readFileSync(file) : "{}");
      });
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
  plugins: [vue(), wails("./bindings"), csp(), mockTasks()],
  build: { target: "safari16", sourcemap: false, chunkSizeWarningLimit: 900 },
  test: { environment: "happy-dom", passWithNoTests: true },
} as any);
