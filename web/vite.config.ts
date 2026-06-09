import react from '@vitejs/plugin-react';
import { defineConfig } from 'vite';

export default defineConfig(({ command }) => ({
    base: command === 'serve' ? '/' : '/static/',
    plugins: [react()],
    build: {
        outDir: '../internal/transport/static',
        emptyOutDir: false,
        assetsDir: 'assets',
        sourcemap: false,
        rollupOptions: {
            output: {
                manualChunks: undefined,
            },
        },
    },
    server: {
        port: 5173,
        proxy: {
            '/api': 'http://localhost:8080',
            '/health': 'http://localhost:8080',
        },
    },
}));
