import { defineConfig } from 'vite';
import { svelte } from '@sveltejs/vite-plugin-svelte';

export default defineConfig({
	plugins: [svelte()],
	server: {
		proxy: {
			'/api': 'http://localhost:8090',
			'/ws': {
				target: 'ws://localhost:8090',
				ws: true
			}
		}
	},
	build: {
		outDir: '../pkg/server/static',
		emptyOutDir: true
	}
});
