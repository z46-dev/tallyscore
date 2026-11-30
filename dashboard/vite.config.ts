import { resolve } from "node:path"
import tailwindcss from "@tailwindcss/vite"
import react from "@vitejs/plugin-react"
import { fileViewerRenderers } from "@file-viewer/vite-plugin"
import { defineConfig } from "vite"

// https://vite.dev/config/
export default defineConfig({
    root: resolve(import.meta.dirname, "./src"),
    plugins: [react(), tailwindcss(), fileViewerRenderers({ formats: ["pdf", "doc", "docx", "txt"], copyAssets: { publicDir: resolve(import.meta.dirname, "./dist"), outDir: resolve(import.meta.dirname, "./dist") }, chunkStrategy: "renderer" })],
    server: {
        host: "::",
        port: 5500,
        strictPort: true,
        allowedHosts: true
    },
    build: {
        outDir: resolve(import.meta.dirname, "./dist"),
        emptyOutDir: true
    },
    resolve: {
        alias: {
            "@": resolve(import.meta.dirname, "./src")
        }
    }
})
