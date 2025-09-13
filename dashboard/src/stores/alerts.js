import { writable, derived, get } from 'svelte/store';

// Alert configuration store
export const alertConfig = writable({
	enabled: true,
	criticalSound: true,
	warningSound: false,
	volume: 0.5,
	soundFile: 'alert'
});

// Previous states for comparison
let previousStates = new Map();

// Sound files (using Web Audio API)
const sounds = {
	alert: 'data:audio/wav;base64,UklGRnoGAABXQVZFZm10IBAAAAABAAEAQB8AAEAfAAABAAgAZGF0YQoGAACBhYqFbF1fdJivrJBhNjVgodDbq2EcBj+a2/LDciUFLIHO8tiJNwgZaLvt559NEAxQp+PwtmMcBjiR1/LMeSwFJHfH8N2QQAoUXrTp66hVFApGn+DyvmwhBSuBzvLYiTcIG2m98OScTgwOUKvn77VgGAY8mdn1 yHkpBChh7Lq6ecAAAAC3vlsAAJ6sVwAAqphdAADj0HEAANmsfAAA3qNwAADjom0AANmNZwAA0YlWAADNnEkAAM2GaQAA06+EAACzokEAALGoTgAAr6NXAAChql4AAJOhWwAAhaxgAAB6p1wAAHG0YgAAa79qAABn0HkAAGDJfgAAX8+BAAAA',
	warning: 'data:audio/wav;base64,UklGRl4FAABXQVZFZm10IBAAAAABAAEARKwAAIhYAQACABAAZGF0YToFAAAAAADj/+P/4//j/+P/4//j/+P/4//j/+P/4//j/+P/4//j/+P/4//j/+P/4//j/+P/4//j/+P/4//k/+T/5P/k/+T/5P/k/+T/5P/k/+T/5P/k/+T/5P/k/+T/5P/k/+T/5P/k/+T/5P/k/+X/5f/l/+X/5f/l/+X/5f/l/+X/5f/l/+X/5f/l/+X/5f/l/+X/5f/l/+X/5f/l/+X/5v/m/+b/5v/m/+b/5v/m/+b/5v/m/+b/5v/m/+b/5v/m/+b/5v/m/+b/5v/m/+b/5v/n/+f/5//n/+f/5//n/+f/5//n/+f/5//n/+f/5//n/+f/5//n/+f/5//n/+f/5//n/+j/6P/o/+j/6P/o/+j/6P/o/+j/6P/o/+j/6P/o/+j/6P/o/+j/6P/o/+j/6P/o/+j/6f/p/+n/6f/p/+n/6f/p/+n/6f/p/+n/6f/p/+n/6f/p/+n/6f/p/+n/6f/p/+n/6f/q/+r/6v/q/+r/6v/q/+r/6v/q/+r/6v/q/+r/6v/q/+r/6v/q/+r/6v/q/+r/6v/q/+v/6//r/+v/6//r/+v/6//r/+v/6//r/+v/6//r/+v/6//r/+v/6//r/+v/6//r/+v/7P/s/+z/7P/s/+z/7P/s/+z/7P/s/+z/7P/s/+z/7P/s/+z/7P/s/+z/7P/s/+z/7P/t/+3/7f/t/+3/7f/t/+3/7f/t/+3/7f/t/+3/7f/t/+3/7f/t/+3/7f/t/+3/7f/t/+7/7v/u/+7/7v/u/+7/7v/u/+7/7v/u/+7/7v/u/+7/7v/u/+7/7v/u/+7/7v/u/+7/7//v/+//7//v/+//7//v/+//7//v/+//7//v/+//7//v/+//7//v/+//7//v/+//7//w//D/8P/w//D/8P/w//D/8P/w//D/8P/w//D/8P/w//D/8P/w//D/8P/w//D/8P/w//H/8f/x//H/8f/x//H/8f/x//H/8f/x//H/8f/x//H/8f/x//H/8f/x//H/8f/x//L/8v/y//L/8v/y//L/8v/y//L/8v/y//L/8v/y//L/8v/y//L/8v/y//L/8v/y//L/8//z//P/8//z//P/8//z//P/8//z//P/8//z//P/8//z//P/8//z//P/8//z//P/8//0//T/9P/0//T/9P/0//T/9P/0//T/9P/0//T/9P/0//T/9P/0//T/9P/0//T/9P/0//X/9f/1//X/9f/1//X/9f/1//X/9f/1//X/9f/1//X/9f/1//X/9f/1//X/9f/1//X/9v/2//b/9v/2//b/9v/2//b/9v/2//b/9v/2//b/9v/2//b/9v/2//b/9v/2//b/9v/3//f/9//3//f/9//3//f/9//3//f/9//3//f/9//3//f/9//3//f/9//3//f/9//3//j/+P/4//j/+P/4//j/+P/4//j/+P/4//j/+P/4//j/+P/4//j/+P/4//j/+P/4//j/+f/5//n/+f/5//n/+f/5//n/+f/5//n/+f/5//n/+f/5//n/+f/5//n/+f/5//n/+f/6//r/+v/6//r/+v/6//r/+v/6//r/+v/6//r/+v/6//r/+v/6//r/+v/6//r/+v/6//v/+//7//v/+//7//v/+//7//v/+//7//v/+//7//v/+//7//v/+//7//v/+//7//v//P/8//z//P/8//z//P/8//z//P/8//z//P/8//z//P/8//z//P/8//z//P/8//z//P/9//3//f/9//3//f/9//3//f/9//3//f/9//3//f/9//3//f/9//3//f/9//3//f/9//7//v/+//7//v/+//7//v/+//7//v/+//7//v/+//7//v/+//7//v/+//7//v/+//7///////////////////////////////////////////////////////////////////////////////////////8AAA=='
};

// Create audio context
let audioContext = null;
let audioBuffers = {};

function initAudio() {
	if (!audioContext) {
		audioContext = new (window.AudioContext || window.webkitAudioContext)();
		// Decode sound data
		Object.entries(sounds).forEach(([name, dataUri]) => {
			fetch(dataUri)
				.then(res => res.arrayBuffer())
				.then(data => audioContext.decodeAudioData(data))
				.then(buffer => {
					audioBuffers[name] = buffer;
				});
		});
	}
}

export function playSound(soundName = 'alert', volume = 0.5) {
	initAudio();
	
	const config = get(alertConfig);
	if (!config.enabled) return;
	
	if (!audioBuffers[soundName]) {
		console.warn(`Sound ${soundName} not loaded yet`);
		return;
	}
	
	const source = audioContext.createBufferSource();
	const gainNode = audioContext.createGain();
	
	source.buffer = audioBuffers[soundName];
	source.connect(gainNode);
	gainNode.connect(audioContext.destination);
	gainNode.gain.value = volume;
	
	source.start(0);
}

export function checkForAlerts(services) {
	const config = get(alertConfig);
	if (!config.enabled) return;
	
	services.forEach(service => {
		const prevState = previousStates.get(service.Service);
		
		// Check if state changed to critical
		if (prevState !== undefined && prevState !== service.State) {
			if (service.State === 2 && config.criticalSound) { // CRITICAL
				playSound('alert', config.volume);
				showNotification('Critical Alert', `${service.Service} is now CRITICAL`, 'error');
			} else if (service.State === 1 && config.warningSound) { // WARNING
				playSound('warning', config.volume * 0.7);
				showNotification('Warning', `${service.Service} is now WARNING`, 'warning');
			}
		}
		
		previousStates.set(service.Service, service.State);
	});
}

function showNotification(title, message, type = 'info') {
	// Check if browser supports notifications
	if (!("Notification" in window)) return;
	
	// Request permission if needed
	if (Notification.permission === "granted") {
		new Notification(title, {
			body: message,
			icon: `/favicon.ico`,
			badge: `/favicon.ico`,
			vibrate: type === 'error' ? [200, 100, 200] : [100],
			tag: `monitor-${Date.now()}`
		});
	} else if (Notification.permission !== "denied") {
		Notification.requestPermission().then(permission => {
			if (permission === "granted") {
				showNotification(title, message, type);
			}
		});
	}
}

// Initialize audio context on first user interaction
if (typeof window !== 'undefined') {
	window.addEventListener('click', initAudio, { once: true });
}
