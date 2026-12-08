import { defineConfig } from 'vite'
import type { Plugin } from 'vite'
import react from '@vitejs/plugin-react'

// The tab's icons are named from web/brand/ (index.html). A build takes each into assets/; the
// development server leaves the link as written, which from / would name the app's page. So, in
// development only, they name the folder where Vite serves it — before Vite reads the page, which would
// otherwise resolve the link against a deeper page's path.
function brandInDevelopment(): Plugin {
  const brand = decodeURIComponent(new URL('../brand/', import.meta.url).pathname)
  return { name: 'brand-in-development', apply: 'serve', transformIndexHtml: { order: 'pre', handler: (html) => html.replaceAll('"../brand/', `"/@fs${brand}`) } }
}

// The built app is embedded into the archdoc binary from web/dist. During development,
// `archdoc serve --dev` proxies the page to this server and the page calls the engine's API,
// which Vite forwards to archdoc on its own port.
// base './' keeps every asset path relative, so the same build works served by archdoc at / and
// published under any subpath — a GitHub Pages project site, say.
export default defineConfig({
  base: './',
  plugins: [react(), brandInDevelopment()],
  build: { outDir: 'dist', emptyOutDir: true },
  // 127.0.0.1, not localhost: the dev build of archdoc proxies to this exact address (web/embed_dev.go),
  // and localhost can resolve to IPv6 alone.
  server: { host: '127.0.0.1', port: 5173, strictPort: true, proxy: { '/api': 'http://127.0.0.1:7474' } },
})
