import { defineConfig } from "vite";

export default defineConfig({
  server: {
    proxy: {
      "/api": {
        target: "http://localhost:8080",
        // TODO 5: remove the "/api" prefix before forwarding
        rewrite: (path) => path.replace(/^\/api/, ""),
      },
    },
  },
});