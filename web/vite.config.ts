import react from "@vitejs/plugin-react";
import { defineConfig } from "vite";

export default defineConfig({
  plugins: [react()],
  // While developing, the Go server runs separately and answers the API requests.
  server: { proxy: { "/api": "http://127.0.0.1:8080" } },
});
