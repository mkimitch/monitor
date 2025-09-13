<script>
	import { onMount, onDestroy } from 'svelte';
	import { sensorConnection, cpuTemp, gpuTemp, cpuLoad, memoryUsage, connectToSensors, disconnectSensors } from '../stores/sensors.js';

	onMount(() => {
		connectToSensors();
	});

	onDestroy(() => {
		disconnectSensors();
	});

	// Consider snapshot data as sufficient to render metrics even if SSE isn't fully open yet
	$: hasAnyData = !!($cpuTemp || $gpuTemp || $cpuLoad || $memoryUsage);
	
	function getTempColor(temp) {
		if (!temp) return 'var(--text-secondary)';
		const value = parseFloat(temp);
		if (value >= 85) return 'var(--error)';
		if (value >= 70) return 'var(--warning)';
		return 'var(--success)';
	}
	
	function getLoadColor(load) {
		if (!load) return 'var(--text-secondary)';
		const value = parseFloat(load);
		if (value >= 90) return 'var(--error)';
		if (value >= 75) return 'var(--warning)';
		return 'var(--success)';
	}
</script>

<div class="hardware-monitor">
	<div class="monitor-header">
		<h3>🖥️ Hardware Monitor</h3>
		<span class="connection-status" class:connected={$sensorConnection.connected}>
			{$sensorConnection.connected ? '● Connected' : '○ Disconnected'}
		</span>
	</div>
	
	{#if $sensorConnection.connected || hasAnyData}
		<div class="metrics-grid">
			<!-- CPU Temperature -->
			<div class="metric-card">
				<div class="metric-icon">🌡️</div>
				<div class="metric-details">
					<div class="metric-label">CPU Temperature</div>
					{#if $cpuTemp}
						<div class="metric-value" style="color: {getTempColor($cpuTemp.max)}">
							{$cpuTemp.max}°C
						</div>
						<div class="metric-sub">avg: {$cpuTemp.avg}°C</div>
					{:else}
						<div class="metric-value">--</div>
					{/if}
				</div>
			</div>
			
			<!-- GPU Temperature -->
			<div class="metric-card">
				<div class="metric-icon">🎮</div>
				<div class="metric-details">
					<div class="metric-label">GPU Temperature</div>
					{#if $gpuTemp}
						<div class="metric-value" style="color: {getTempColor($gpuTemp.max)}">
							{$gpuTemp.max}°C
						</div>
						<div class="metric-sub">avg: {$gpuTemp.avg}°C</div>
					{:else}
						<div class="metric-value">--</div>
					{/if}
				</div>
			</div>
			
			<!-- CPU Load -->
			<div class="metric-card">
				<div class="metric-icon">📊</div>
				<div class="metric-details">
					<div class="metric-label">CPU Load</div>
					{#if $cpuLoad}
						<div class="metric-value" style="color: {getLoadColor($cpuLoad)}">
							{$cpuLoad}%
						</div>
					{:else}
						<div class="metric-value">--</div>
					{/if}
				</div>
			</div>
			
			<!-- Memory Usage -->
			<div class="metric-card">
				<div class="metric-icon">💾</div>
				<div class="metric-details">
					<div class="metric-label">Memory Usage</div>
					{#if $memoryUsage}
						<div class="metric-value" style="color: {getLoadColor($memoryUsage.percent)}">
							{$memoryUsage.percent}%
						</div>
						<div class="metric-sub">{$memoryUsage.used}/{$memoryUsage.total} GB</div>
					{:else}
						<div class="metric-value">--</div>
					{/if}
				</div>
			</div>
		</div>
	{:else if $sensorConnection.error}
		<div class="error-message">
			{$sensorConnection.error}
			<div class="error-hint">Make sure LHM service is running on port 8888</div>
		</div>
	{:else}
		<div class="loading">Connecting to sensor stream...</div>
	{/if}
</div>

<style>
	.hardware-monitor {
		background: var(--bg-secondary);
		border: 1px solid var(--border-color);
		border-radius: 8px;
		padding: 20px;
	}
	
	.monitor-header {
		align-items: center;
		display: flex;
		justify-content: space-between;
		margin-bottom: 20px;
	}
	
	.monitor-header h3 {
		color: var(--text-primary);
		font-size: 1.2rem;
		margin: 0;
	}
	
	.connection-status {
		color: var(--text-secondary);
		font-size: 0.875rem;
	}
	
	.connection-status.connected {
		color: var(--success);
	}
	
	.metrics-grid {
		display: grid;
		gap: 15px;
		grid-template-columns: repeat(auto-fit, minmax(200px, 1fr));
	}
	
	.metric-card {
		background: var(--bg-tertiary);
		border-radius: 6px;
		display: flex;
		gap: 12px;
		padding: 15px;
	}
	
	.metric-icon {
		font-size: 2rem;
	}
	
	.metric-details {
		flex: 1;
	}
	
	.metric-label {
		color: var(--text-tertiary);
		font-size: 0.75rem;
		margin-bottom: 4px;
		text-transform: uppercase;
	}
	
	.metric-value {
		font-size: 1.5rem;
		font-weight: 600;
		line-height: 1;
	}
	
	.metric-sub {
		color: var(--text-secondary);
		font-size: 0.875rem;
		margin-top: 4px;
	}
	
	.error-message {
		color: var(--error);
		padding: 20px;
		text-align: center;
	}
	
	.error-hint {
		color: var(--text-secondary);
		font-size: 0.875rem;
		margin-top: 8px;
	}
	
	.loading {
		color: var(--text-secondary);
		padding: 20px;
		text-align: center;
	}
</style>
