import { sveltekit } from '@sveltejs/kit/vite';
import { defineConfig } from 'vite';
import { SvelteKitPWA } from '@vite-pwa/sveltekit';

export default defineConfig({
  plugins: [
    sveltekit(),
    SvelteKitPWA({
      registerType: 'autoUpdate',
      manifest: {
        name: 'Training Log',
        short_name: 'Training',
        description: 'Martial arts, calisthenics, and gym training log',
        theme_color: '#00d2a8',
        background_color: '#0b1220',
        display: 'standalone',
        orientation: 'portrait',
        start_url: '/',
        icons: [
          {
            src: '/icons/icon-192.png',
            sizes: '192x192',
            type: 'image/png'
          },
          {
            src: '/icons/icon-512.png',
            sizes: '512x512',
            type: 'image/png'
          },
          {
            src: '/icons/icon-512-maskable.png',
            sizes: '512x512',
            type: 'image/png',
            purpose: 'maskable'
          }
        ]
      },
      // Custom service worker (src/service-worker.ts): precache + the offline
      // API strategy (network-first reads, queued idempotent writes, and the
      // checkpoint fallback that lets the runner resume mid-set offline).
      strategies: 'injectManifest',
      injectManifest: {
        swSrc: 'src/service-worker.ts',
        swDest: 'service-worker.js',
        // Patterns are scoped to client/ on purpose: the plugin's glob
        // directory is .svelte-kit/output (BOTH build outputs), and unscoped
        // patterns sweep in server-build artifacts (server/_app/...) that
        // don't exist as real URLs — the precache then 404s at install. The
        // plugin strips the client/ prefix from entries, and its own
        // defaults are client-scoped for exactly this reason.
        globPatterns: ['client/**/*.{js,css,html,svg,png,webp,woff2,mp3,ogg}'],
        // adapter-static writes index.html *after* vite-pwa builds the
        // precache manifest, so the SPA shell ('/') is missing from it. The
        // navigation fallback handler then throws non-precached-url. Add it
        // explicitly with a per-build revision so the new SW re-fetches the
        // shell when we deploy.
        additionalManifestEntries: [
          { url: '/', revision: `${Date.now()}` }
        ]
      }
    })
  ],
  server: {
    proxy: {
      '/v1': {
        target: 'http://localhost:18080',
        changeOrigin: false
      }
    }
  }
});
