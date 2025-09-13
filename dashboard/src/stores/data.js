import { writable } from 'svelte/store';

export const services = writable([]);
export const stats = writable({
	total_services: 0,
	ok_count: 0,
	warning_count: 0,
	critical_count: 0,
	unknown_count: 0
});

export function setServices(data) {
	services.set(data || []);
}

export function setStats(data) {
	stats.set(data || {
		total_services: 0,
		ok_count: 0,
		warning_count: 0,
		critical_count: 0,
		unknown_count: 0
	});
}

export function updateService(serviceData) {
	services.update(list => {
		const index = list.findIndex(s => s.Service === serviceData.Service);
		if (index >= 0) {
			list[index] = serviceData;
		} else {
			list.push(serviceData);
		}
		return [...list];
	});
}
