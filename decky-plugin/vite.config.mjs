import { get } from "node:http";
import { defineConfig } from "vite";

export default defineConfig({
  server: { host: "127.0.0.1", port: 5173, strictPort: true },
  build: { outDir: "browser-dist" },
  plugins: [{
    name: "deckmate-local-core",
    configureServer(server) {
      const socketPath = process.env.DECKMATE_SOCKET;
      server.middlewares.use((request, response, next) => {
        if (request.method !== "GET" || request.url !== "/api/version") {
          next();
          return;
        }

        function unavailable() {
          response.writeHead(503).end();
        }

        if (!socketPath) {
          unavailable();
          return;
        }
        const upstream = get({ socketPath, path: "/version", timeout: 2000 }, (reply) => {
          response.writeHead(reply.statusCode ?? 502, {
            "Content-Type": reply.headers["content-type"] ?? "application/json",
          });
          reply.on("error", () => response.destroy());
          reply.pipe(response);
        });
        upstream.on("timeout", () => upstream.destroy(new Error("Core request timed out")));
        upstream.on("error", () => {
          if (response.headersSent) response.destroy();
          else unavailable();
        });
        response.on("close", () => upstream.destroy());
      });
    },
  }],
});
