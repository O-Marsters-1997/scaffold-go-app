import { defineConfig } from "vite";
import solid from "vite-plugin-solid";

export default defineConfig({
  plugins: [solid()],
  define: { "process.env.NODE_ENV": JSON.stringify("production") },
  build: {
    outDir: "internal/web/assets/dist",
    emptyOutDir: false,
    lib: {
      entry: { counter: "web/src/counter.tsx" },
      formats: ["es"],
      fileName: (_format, entryName) => `${entryName}.js`,
    },
    rollupOptions: { output: { entryFileNames: "[name].js", chunkFileNames: "[name].js" } },
  },
});
