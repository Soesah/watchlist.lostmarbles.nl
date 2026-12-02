import { defineConfig } from 'vitest/config';
import vue from '@vitejs/plugin-vue';
import { fileURLToPath, URL } from 'node:url';

export default defineConfig({
  plugins: [vue()],
  resolve: {
    alias: { '@': fileURLToPath(new URL('./src', import.meta.url)) },
  },
  css: {
    preprocessorOptions: { less: { math: "always" } },
  },
  server: {
    port: 8484,
    proxy: {
      '/api': { target: 'http://localhost:8182', changeOrigin: true },
    },
  },
  test: {
    environment: 'jsdom',
    globals: true,
    include: ["src/**/*.spec.ts", "tests/**/*.spec.ts"],
  },
});
