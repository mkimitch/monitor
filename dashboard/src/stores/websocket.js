import { writable } from 'svelte/store';
import { services, stats, updateService, setServices, setStats } from './data.js';

function createWebSocketStore() {
	const { subscribe, set, update } = writable({
		connected: false,
		lastUpdate: new Date().toLocaleTimeString()
	});

	let ws = null;
	let reconnectTimer = null;

	function connect() {
		const protocol = window.location.protocol === 'https:' ? 'wss:' : 'ws:';
		const wsUrl = `${protocol}//${window.location.host}/ws`;

		ws = new WebSocket(wsUrl);

		ws.onopen = () => {
			console.log('WebSocket connected');
			update(state => ({
				...state,
				connected: true,
				lastUpdate: new Date().toLocaleTimeString()
			}));
		};

		ws.onmessage = (event) => {
			const message = JSON.parse(event.data);
			
			update(state => ({
				...state,
				lastUpdate: new Date().toLocaleTimeString()
			}));

			switch (message.type) {
				case 'initial_services':
					setServices(message.data);
					break;
				case 'initial_stats':
					setStats(message.data);
					break;
				case 'service_update':
					updateService(message.data);
					break;
				case 'stats_update':
					setStats(message.data);
					break;
			}
		};

		ws.onerror = (error) => {
			console.error('WebSocket error:', error);
		};

		ws.onclose = () => {
			console.log('WebSocket disconnected');
			update(state => ({
				...state,
				connected: false
			}));

			// Auto-reconnect after 3 seconds
			if (reconnectTimer) clearTimeout(reconnectTimer);
			reconnectTimer = setTimeout(() => connect(), 3000);
		};
	}

	function disconnect() {
		if (reconnectTimer) {
			clearTimeout(reconnectTimer);
			reconnectTimer = null;
		}
		if (ws) {
			ws.close();
			ws = null;
		}
	}

	return {
		subscribe,
		connect,
		disconnect
	};
}

export const websocket = createWebSocketStore();
