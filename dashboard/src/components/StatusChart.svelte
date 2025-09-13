<script>
	import { onMount } from 'svelte';
	import Chart from 'chart.js/auto';
	
	export let services = [];
	export let stats = {};
	
	let canvas;
	let chart;
	
	$: if (chart && stats) {
		updateChart();
	}
	
	onMount(() => {
		const ctx = canvas.getContext('2d');
		chart = new Chart(ctx, {
			type: 'doughnut',
			data: {
				labels: ['OK', 'Warning', 'Critical', 'Unknown'],
				datasets: [{
					data: [
						stats.ok_count || 0,
						stats.warning_count || 0,
						stats.critical_count || 0,
						stats.unknown_count || 0
					],
					backgroundColor: ['#10b981', '#f59e0b', '#ef4444', '#6b7280'],
					borderWidth: 0
				}]
			},
			options: {
				responsive: true,
				maintainAspectRatio: false,
				plugins: {
					legend: {
						position: 'bottom',
						labels: {
							color: '#cbd5e1'
						}
					}
				}
			}
		});
		
		return () => {
			if (chart) chart.destroy();
		};
	});
	
	function updateChart() {
		if (!chart) return;
		chart.data.datasets[0].data = [
			stats.ok_count || 0,
			stats.warning_count || 0,
			stats.critical_count || 0,
			stats.unknown_count || 0
		];
		chart.update('none'); // No animation for real-time updates
	}
</script>

<div class="chart-container">
	<h2>Service Status Distribution</h2>
	<canvas bind:this={canvas}></canvas>
</div>

<style>
	.chart-container {
		background: var(--bg-secondary);
		border: 1px solid var(--border-color);
		border-radius: 8px;
		padding: 20px;
	}

	.chart-container h2 {
		color: var(--text-primary);
		font-size: 1.25rem;
		margin-bottom: 15px;
	}

	canvas {
		height: 300px !important;
	}
</style>
