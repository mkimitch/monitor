import { writable, derived } from 'svelte/store';

// Filter configuration
export const filterConfig = writable({
	searchTerm: '',
	selectedGroups: [],
	selectedStatuses: [],
	sortBy: 'name', // name, status, lastCheck
	sortDirection: 'asc'
});

// Service groups configuration
export const serviceGroups = writable({
	'Network': ['http-example', 'ping-gateway', 'ping-google-dns'],
	'System': ['cpu-usage', 'memory-usage', 'disk-usage-all', 'system-temp'],
	'Database': [],
	'Application': []
});

// Get group for a service
export function getServiceGroup(serviceName, groups) {
	for (const [groupName, services] of Object.entries(groups)) {
		if (services.includes(serviceName)) {
			return groupName;
		}
	}
	return 'Ungrouped';
}

// Create filtered services store
export function createFilteredServices(services) {
	return derived(
		[services, filterConfig, serviceGroups],
		([$services, $filterConfig, $serviceGroups]) => {
			let filtered = [...$services];
			
			// Search filter
			if ($filterConfig.searchTerm) {
				const term = $filterConfig.searchTerm.toLowerCase();
				filtered = filtered.filter(s => 
					s.Service.toLowerCase().includes(term) ||
					s.Output.toLowerCase().includes(term)
				);
			}
			
			// Group filter
			if ($filterConfig.selectedGroups.length > 0) {
				filtered = filtered.filter(s => {
					const group = getServiceGroup(s.Service, $serviceGroups);
					return $filterConfig.selectedGroups.includes(group);
				});
			}
			
			// Status filter
			if ($filterConfig.selectedStatuses.length > 0) {
				filtered = filtered.filter(s => 
					$filterConfig.selectedStatuses.includes(s.State)
				);
			}
			
			// Sorting
			filtered.sort((a, b) => {
				let compareValue = 0;
				
				switch ($filterConfig.sortBy) {
					case 'name':
						compareValue = a.Service.localeCompare(b.Service);
						break;
					case 'status':
						compareValue = a.State - b.State;
						break;
					case 'lastCheck':
						compareValue = new Date(b.TS) - new Date(a.TS);
						break;
				}
				
				return $filterConfig.sortDirection === 'asc' ? compareValue : -compareValue;
			});
			
			return filtered;
		}
	);
}
