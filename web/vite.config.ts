import { defineConfig } from 'vite';
import { svelte } from '@sveltejs/vite-plugin-svelte';

// The server only allows scripts, styles and fonts from its own files, so nothing is inlined.
export default defineConfig({
  base: './',
  plugins: [svelte()],
  build: { target: 'es2023', assetsInlineLimit: 0, cssCodeSplit: false, modulePreload: { polyfill: false }, reportCompressedSize: false },
  server: { proxy: Object.fromEntries(['/api', '/img', '/go'].map((p) => [p, process.env.JELLYNFO_URL || 'http://127.0.0.1:5359'])) },
});
