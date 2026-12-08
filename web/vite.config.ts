import adapter from "@sveltejs/adapter-static";
import { sveltekit } from "@sveltejs/kit/vite";
import { defineConfig } from "vite";

export default defineConfig({
    plugins: [sveltekit({ adapter: adapter() })],
    server: {
        host: "127.0.0.1",
        proxy: {
            "/api/events": {
                target: "http://127.0.0.1:8080",
                changeOrigin: true,
            },
        },
    },
});
