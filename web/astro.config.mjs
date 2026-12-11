import { defineConfig } from 'astro/config';
import { contentWatch } from './scripts/content-watch.mjs';

export default defineConfig({
  site: 'https://shell-explain.ninegene.com',
  output: 'static',
  trailingSlash: 'always',
  devToolbar: { enabled: false },
  // Dev and preview port, unique per repo so dev servers from different repos can run
  // together (workspace port registry: ninegene/.github AGENTS-base.md, "Local dev ports").
  server: { host: '127.0.0.1', port: 4410 },
  vite: {
    plugins: [contentWatch()],
    server: { strictPort: true },
    // Never inline scripts into pages: the site's Content-Security-Policy allows only
    // script-src 'self' (infra/pulumi/index.ts).
    build: { assetsInlineLimit: 0 },
  },
});
