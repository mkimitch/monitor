<script>
	import { onMount, onDestroy } from 'svelte';
	import ServiceCard from './components/ServiceCard.svelte';
	import StatsBar from './components/StatsBar.svelte';
	import StatusChart from './components/StatusChart.svelte';
	import FilterControls from './components/FilterControls.svelte';
	import TrendGraph from './components/TrendGraph.svelte';
	import DependencyMap from './components/DependencyMap.svelte';
	import HardwareMonitor from './components/HardwareMonitor.svelte';
	import { websocket } from './stores/websocket.js';
	import { services, stats } from './stores/data.js';
	import { createFilteredServices } from './stores/filters.js';
	import { checkForAlerts } from './stores/alerts.js';
	import { connectToSensors, disconnectSensors } from './stores/sensors.js';
	
	const filteredServices = createFilteredServices(services);
	let selectedService = null;
	
	// Check for alerts on service updates
	$: checkForAlerts($services);

	onMount(() => {
		websocket.connect();
		connectToSensors();
	});

	onDestroy(() => {
		websocket.disconnect();
		disconnectSensors();
	});
</script>

<div class="container">
	<header>
		<h1>🖥️ System Monitor Dashboard</h1>
		<StatsBar stats={$stats} />
	</header>

	<main>
		<FilterControls />
		
		<section class="hardware-section">
			<HardwareMonitor />
		</section>
		
		<section class="services-grid">
			{#each $filteredServices as service (service.Service)}
				<button 
					class="service-button"
					on:click={() => selectedService = service.Service}
					aria-label="View details for {service.Service}"
				>
					<ServiceCard {service} />
				</button>
			{/each}
		</section>

		<section class="charts-section">
			<StatusChart services={$filteredServices} stats={$stats} />
			{#if selectedService}
				<TrendGraph serviceName={selectedService} on:close={() => selectedService = null} />
			{/if}
		</section>
		
		<section class="dependency-section">
			<DependencyMap />
		</section>
	</main>

	<footer>
		<div class="status-info">
			<span class="connection-status" class:connected={$websocket.connected}>
				{#if $websocket.connected}
					● Connected (Real-time)
				{:else}
					○ Disconnected
				{/if}
			</span>
			<span class="last-update">
				Last update: {$websocket.lastUpdate}
			</span>
		</div>
	</footer>
</div>

<style>
	header {
		margin-bottom: 30px;
	}

	header h1 {
		color: var(--text-primary);
		font-size: 2rem;
		margin-bottom: 20px;
	}

	.services-grid {
		display: grid;
		gap: 20px;
		grid-template-columns: repeat(auto-fill, minmax(350px, 1fr));
		margin-bottom: 40px;
	}
	
	.service-button {
		background: transparent;
		border: none;
		cursor: pointer;
		padding: 0;
		text-align: left;
		width: 100%;
	}
	
	.service-button:focus {
		outline: 2px solid var(--success);
		outline-offset: 2px;
	}

	.hardware-section {
		margin-bottom: 20px;
	}
	
	.charts-section {
		display: grid;
		gap: 20px;
		grid-template-columns: repeat(auto-fit, minmax(500px, 1fr));
		margin-bottom: 40px;
	}

	footer {
		margin-top: 40px;
		padding: 20px 0;
		text-align: center;
	}

	.status-info {
		align-items: center;
		color: var(--text-secondary);
		display: flex;
		gap: 20px;
		justify-content: center;
	}

	.connection-status {
		font-weight: 600;
	}

	.connection-status.connected {
		color: var(--success);
	}

	@media (max-width: 768px) {
		.services-grid {
			grid-template-columns: 1fr;
		}
		
		.charts-section {
			grid-template-columns: 1fr;
		}
	}
</style>
