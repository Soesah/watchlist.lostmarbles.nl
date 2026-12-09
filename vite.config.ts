import { defineConfig } from 'vitest/config';
import vue from '@vitejs/plugin-vue';
import { readFileSync } from 'node:fs';
import { fileURLToPath, URL } from 'node:url';

const packageJSON: { version: string } = JSON.parse(
  readFileSync(new URL('./package.json', import.meta.url), 'utf8'),
);
if (typeof packageJSON.version !== 'string' || !packageJSON.version) {
  throw new Error('package.json must contain a version');
}

export default defineConfig({
  plugins: [vue()],
  define: {
    __APP_VERSION__: JSON.stringify(packageJSON.version),
  },
  resolve: {
    alias: { '@': fileURLToPath(new URL('./src', import.meta.url)) },
  },
  css: {
    preprocessorOptions: { less: { math: "always" } },
  },
  server: {
    port: 8484,
    proxy: {
      '/api': { target: 'http://localhost:8182' },
    },
  },
  test: {
    environment: 'jsdom',
    globals: true,
    include: ["src/**/*.spec.ts", "tests/**/*.spec.ts"],
  },
});
