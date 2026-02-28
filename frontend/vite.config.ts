import { defineConfig } from 'vite';
import { svelte } from '@sveltejs/vite-plugin-svelte';
import path from 'node:path';

export default defineConfig({
  plugins: [svelte()],
  resolve: {
    alias: {
      $lib: path.resolve('./src/lib'),
      $routes: path.resolve('./src/routes')
    }
  },
  clearScreen: false,
  server: {
    strictPort: true
  }
});
