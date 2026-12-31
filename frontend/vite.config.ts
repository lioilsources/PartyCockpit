import { defineConfig, type Plugin } from 'vite';
import { svelte } from '@sveltejs/vite-plugin-svelte';

const backend = process.env.PC_BACKEND ?? 'http://localhost:8098';

// The wall (D23) is a second page with its own bundle; the Go server maps
// /wall/… to it, this does the same for vite dev.
const wallPages: Plugin = {
  name: 'wall-pages',
  configureServer(server) {
    server.middlewares.use((req, _res, next) => {
      if (req.url?.startsWith('/wall/')) req.url = '/wall.html';
      next();
    });
  },
};

export default defineConfig({
  plugins: [svelte(), wallPages],
  server: {
    host: true,
    proxy: {
      '/api': backend,
      '/files': backend,
      '/webtoon': backend,
      '/stylemaps': backend,
      '/glyphs': backend,
      '/ws': { target: backend.replace(/^http/, 'ws'), ws: true },
    },
  },
  build: {
    outDir: 'dist',
    emptyOutDir: true,
    chunkSizeWarningLimit: 1200,
    rollupOptions: { input: { main: 'index.html', wall: 'wall.html' } },
  },
});
