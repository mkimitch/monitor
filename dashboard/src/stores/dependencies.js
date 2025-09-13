import { writable, derived } from 'svelte/store';

// Service dependency configuration
export const serviceDependencies = writable({
	'http-example': ['ping-gateway'], // HTTP depends on gateway connectivity
	'ping-gateway': [], // Gateway has no dependencies
	'ping-google-dns': ['ping-gateway'], // External DNS depends on gateway
	'cpu-usage': [],
	'memory-usage': [],
	'disk-usage-all': [],
	'system-temp': []
});

// Calculate cascade failures
export function getCascadeImpact(failedService, dependencies) {
	const impacted = new Set();
	const toCheck = [failedService];
	
	while (toCheck.length > 0) {
		const current = toCheck.pop();
		
		// Find services that depend on the current service
		for (const [service, deps] of Object.entries(dependencies)) {
			if (deps.includes(current) && !impacted.has(service)) {
				impacted.add(service);
				toCheck.push(service);
			}
		}
	}
	
	return Array.from(impacted);
}

// Create dependency health status
export const dependencyHealth = derived(
	[serviceDependencies],
	([$dependencies]) => {
		const health = {};
		
		for (const [service, deps] of Object.entries($dependencies)) {
			health[service] = {
				directDependencies: deps,
				cascadeImpact: getCascadeImpact(service, $dependencies)
			};
		}
		
		return health;
	}
);
