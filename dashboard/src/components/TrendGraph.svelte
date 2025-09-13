<script>
	import { onMount, onDestroy } from 'svelte';
	import { createEventDispatcher } from 'svelte';
	import Chart from 'chart.js/auto';
	import 'chartjs-adapter-date-fns';
	
	export let serviceName;
	
	const dispatch = createEventDispatcher();
	let canvas;
	let chart;
	let historyData = [];
	let interval;
	
	onMount(() => {
		loadHistory();
		// Refresh every 30 seconds
		interval = setInterval(loadHistory, 30000);
	});
	
	onDestroy(() => {
		if (chart) chart.destroy();
		if (interval) clearInterval(interval);
	});
	
	async function loadHistory() {
		try {
			const response = await fetch(`/api/history?service=${serviceName}&hours=24`);
			historyData = await response.json();
			updateChart();
		} catch (error) {
			console.error('Failed to load history:', error);
		}
	}
	
	function updateChart() {
		const ctx = canvas?.getContext('2d');
		if (!ctx) return;
		
		// Prepare data
		const chartData = historyData.map(item => ({
			x: new Date(item.TS),
			y: item.DurationMS,
			state: item.State
		}));
		
		// Group by state for coloring
		const datasets = [
			{
				label: 'Response Time (ms)',
				data: chartData,
				borderColor: '#3b82f6',
				backgroundColor: chartData.map(d => {
					switch(d.state) {
						case 0: return '#10b981'; // OK
						case 1: return '#f59e0b'; // WARNING
						case 2: return '#ef4444'; // CRITICAL
						default: return '#6b7280'; // UNKNOWN
					}
				}),
				tension: 0.1,
				fill: false,
				pointRadius: 3,
				pointHoverRadius: 5
			}
		];
		
		if (chart) {
			chart.data.datasets = datasets;
			chart.update();
		} else {
			chart = new Chart(ctx, {
				type: 'line',
				data: { datasets },
				options: {
					responsive: true,
					maintainAspectRatio: false,
					interaction: {
						mode: 'index',
						intersect: false
					},
					plugins: {
						title: {
							display: true,
							text: `${serviceName} - 24 Hour Trend`,
							color: '#cbd5e1',
							font: { size: 16 }
						},
						legend: {
							display: false
						},
						tooltip: {
							callbacks: {
								afterLabel: (context) => {
									const states = ['OK', 'WARNING', 'CRITICAL', 'UNKNOWN'];
									return `Status: ${states[context.raw.state]}`;
								}
							}
						}
					},
					scales: {
						x: {
							type: 'time',
							time: {
								displayFormats: {
									hour: 'HH:mm',
									minute: 'HH:mm'
								}
							},
							ticks: { color: '#94a3b8' },
							grid: { color: '#334155' }
						},
						y: {
							title: {
								display: true,
								text: 'Response Time (ms)',
								color: '#94a3b8'
							},
							ticks: { color: '#94a3b8' },
							grid: { color: '#334155' }
						}
					}
				}
			});
		}
	}
</script>

<div class="trend-graph">
	<button class="close-button" on:click={() => dispatch('close')}>✕</button>
	<canvas bind:this={canvas}></canvas>
</div>

<style>
	.trend-graph {
		background: var(--bg-secondary);
		border: 1px solid var(--border-color);
		border-radius: 8px;
		padding: 20px;
		position: relative;
	}
	
	.close-button {
		background: var(--bg-tertiary);
		border: 1px solid var(--border-color);
		border-radius: 4px;
		color: var(--text-primary);
		cursor: pointer;
		font-size: 1.2rem;
		padding: 4px 8px;
		position: absolute;
		right: 10px;
		top: 10px;
	}
	
	.close-button:hover {
		background: var(--border-color);
	}
	
	canvas {
		height: 300px !important;
	}
</style>
