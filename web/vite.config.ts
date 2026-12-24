import react from '@vitejs/plugin-react';
import { defineConfig } from 'vite';

// Two build targets share this config:
//   vite build                  → the web app served by the Go backend (base /static/)
//   vite build --mode android   → the self-contained on-device build for the Android APK:
//                                 no backend, served from the app's own assets (base /),
//                                 output consumed by Capacitor (see capacitor.config.json).
// `vite --mode android` runs the same offline build in a desktop browser for development.
export default defineConfig(({ command, mode }) => {
    const android = mode === 'android';

    return {
        base: android || command === 'serve' ? '/' : '/static/',
        plugins: [react()],
        // A boolean literal, so every `if (IS_OFFLINE)` branch is removed from the server build.
        define: { __MP_OFFLINE__: JSON.stringify(android) },
        build: android
            ? {
                outDir: 'dist-android',
                emptyOutDir: true,
                assetsDir: 'assets',
                sourcemap: false,
            }
            : {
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
    };
});
