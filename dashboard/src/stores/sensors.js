import { writable, derived } from 'svelte/store';

// Sensor data store
export const sensorData = writable({
	timestamp: null,
	temperature: [],
	load: [],
	clock: [],
	power: [],
	fan: [],
	voltage: [],
	storage: []
});

// Connection status
export const sensorConnection = writable({
	connected: false,
	error: null
});

let eventSource = null;

export function connectToSensors() {
	if (eventSource) {
		eventSource.close();
	}

	try {
		// Prime sensor data with a one-shot snapshot (helps if SSE is delayed)
		fetch('/lhm/api/sensors')
			.then(res => res.ok ? res.json() : null)
			.then(data => {
				if (!data) return;
				const ts = data.Timestamp ?? data.timestamp ?? null;
				sensorData.set({
					timestamp: ts ? new Date(ts) : null,
					temperature: data.Temperature ?? data.temperature ?? [],
					load: data.Load ?? data.load ?? [],
					clock: data.Clock ?? data.clock ?? [],
					power: data.Power ?? data.power ?? [],
					fan: data.Fan ?? data.fan ?? [],
					voltage: data.Voltage ?? data.voltage ?? [],
					storage: data.Storage ?? data.storage ?? []
				});
			})
			.catch(() => {/* ignore snapshot errors */});

		// Use same-origin reverse proxy exposed by Go server at /lhm/*
		// This avoids CORS/mixed-origin issues and works in production builds
		eventSource = new EventSource('/lhm/api/stream');
		
		eventSource.onopen = () => {
			sensorConnection.set({ connected: true, error: null });
			console.log('Connected to LHM sensor stream');
		};

		eventSource.onmessage = (event) => {
			try {
				const data = JSON.parse(event.data);
				// Mark as connected on first successful message as some proxies delay onopen
				sensorConnection.set({ connected: true, error: null });
				// Support both PascalCase and camelCase payloads
				const ts = data.Timestamp ?? data.timestamp ?? null;
				sensorData.set({
					timestamp: ts ? new Date(ts) : null,
					temperature: data.Temperature ?? data.temperature ?? [],
					load: data.Load ?? data.load ?? [],
					clock: data.Clock ?? data.clock ?? [],
					power: data.Power ?? data.power ?? [],
					fan: data.Fan ?? data.fan ?? [],
					voltage: data.Voltage ?? data.voltage ?? [],
					storage: data.Storage ?? data.storage ?? []
				});
			} catch (error) {
				console.error('Failed to parse sensor data:', error);
			}
		};

		eventSource.onerror = (error) => {
			console.error('SSE connection error:', error);
			sensorConnection.set({ 
				connected: false, 
				error: 'Connection to LHM service lost' 
			});
			
			// Reconnect after 5 seconds
			setTimeout(() => connectToSensors(), 5000);
		};
	} catch (error) {
		console.error('Failed to connect to LHM service:', error);
		sensorConnection.set({ 
			connected: false, 
			error: 'LHM service unavailable' 
		});
	}
}

export function disconnectSensors() {
	if (eventSource) {
		eventSource.close();
		eventSource = null;
		sensorConnection.set({ connected: false, error: null });
	}
}

// Derived stores for specific metrics
export const cpuTemp = derived(sensorData, $data => {
	const temps = $data.temperature || [];
	if (!temps.length) return null;

	const byNameEq = (n) => temps.find(s => (s.Name || '').toLowerCase() === n);
	const byNameHas = (n) => temps.filter(s => (s.Name || '').toLowerCase().includes(n));

	// Prefer strong CPU indicators in order
	const cpuPackage = byNameEq('cpu package');
	const coreMax = byNameEq('core max');
	const coreAvg = byNameEq('core average');
	const cpuCoreGeneric = byNameEq('cpu core'); // from Nuvoton
	const perCore = byNameHas('cpu core #');

	let sensors = [];
	if (perCore.length) sensors = perCore;
	else if (cpuPackage) sensors = [cpuPackage];
	else if (coreMax || coreAvg) sensors = [coreMax || coreAvg];
	else if (cpuCoreGeneric) sensors = [cpuCoreGeneric];
	else {
		// Fallback: anything with CPU in name and Temperature type, excluding GPU
		sensors = temps.filter(t => {
			const name = (t.Name || '').toLowerCase();
			const hw = (t.Hardware || '').toLowerCase();
			return (name.includes('cpu') || hw.includes('intel') || hw.includes('amd')) && !name.includes('gpu') && !hw.includes('nvidia') && !hw.includes('radeon');
		});
	}

	if (!sensors.length) return null;

	const values = sensors.map(s => Number(s.Value) || 0);
	const avg = values.reduce((a, b) => a + b, 0) / values.length;
	const max = Math.max(...values);
	return { avg: avg.toFixed(1), max: max.toFixed(1), sensors };
});

export const gpuTemp = derived(sensorData, $data => {
	const temps = $data.temperature || [];
	if (!temps.length) return null;

	const byNameEq = (n) => temps.find(s => (s.Name || '').toLowerCase() === n);
	const byNameHas = (n) => temps.filter(s => (s.Name || '').toLowerCase().includes(n));

	// Prefer typical GPU sensors
	const hotSpot = byNameEq('gpu hot spot') || byNameEq('gpu hotspot');
	const gpuCore = byNameEq('gpu core');
	let sensors = [];
	if (hotSpot) sensors = [hotSpot];
	else if (gpuCore) sensors = [gpuCore];
	else {
		sensors = byNameHas('gpu');
		if (!sensors.length) {
			// Fallback by hardware vendor
			sensors = temps.filter(t => {
				const hw = (t.Hardware || '').toLowerCase();
				return hw.includes('nvidia') || hw.includes('radeon') || hw.includes('graphics') || hw.includes('gpu');
			});
		}
	}

	if (!sensors.length) return null;
	const values = sensors.map(s => Number(s.Value) || 0);
	const avg = values.reduce((a, b) => a + b, 0) / values.length;
	const max = Math.max(...values);
	return { avg: avg.toFixed(1), max: max.toFixed(1), sensors };
});

export const cpuLoad = derived(sensorData, $data => {
	const totalLoad = $data.load.find(l => 
		l.Name?.toLowerCase().includes('cpu total') ||
		l.Name?.toLowerCase().includes('total')
	);
	return totalLoad ? totalLoad.Value.toFixed(1) : null;
});

export const memoryUsage = derived(sensorData, $data => {
	const memUsed = $data.storage.find(s => s.Name === 'Memory Used');
	const memAvail = $data.storage.find(s => s.Name === 'Memory Available');
	
	if (memUsed && memAvail) {
		const total = memUsed.Value + memAvail.Value;
		const percent = (memUsed.Value / total * 100).toFixed(1);
		return {
			used: memUsed.Value.toFixed(1),
			total: total.toFixed(1),
			percent
		};
	}
	return null;
});
