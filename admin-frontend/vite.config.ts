import { defineConfig } from "vite";
import react from "@vitejs/plugin-react";

// Served under /admin by the admin Go binary; base must match the nginx prefix.
export default defineConfig({
  base: "/admin/",
  plugins: [react()],
  build: { outDir: "dist", emptyOutDir: true },
});
