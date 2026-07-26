import { defineConfig } from "vite";
import react from "@vitejs/plugin-react";

// Served at the site root by the public read-only Go binary.
export default defineConfig({
  base: "/",
  plugins: [react()],
  build: { outDir: "dist", emptyOutDir: true },
});
