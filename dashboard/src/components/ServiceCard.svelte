<script>
	export let service;

	$: statusClass = ['ok', 'warning', 'critical', 'unknown'][service.State];
	$: statusIcon = ['✓', '⚠', '✗', '?'][service.State];
	$: statusName = ['OK', 'WARNING', 'CRITICAL', 'UNKNOWN'][service.State];
	
	$: metrics = parseMetrics(service.Output);
	$: outputText = service.Output.split('|')[0];
	
	function parseMetrics(output) {
		const match = output.match(/\|(.*)/);
		return match ? match[1].trim() : '';
	}
	
	function formatTime(timestamp) {
		const date = new Date(timestamp);
		const now = new Date();
		const diff = now - date;
		
		if (diff < 60000) {
			return `${Math.floor(diff / 1000)}s ago`;
		} else if (diff < 3600000) {
			return `${Math.floor(diff / 60000)}m ago`;
		} else if (diff < 86400000) {
			return `${Math.floor(diff / 3600000)}h ago`;
		} else {
			return date.toLocaleString();
		}
	}
</script>

<div class="service-card status-{service.State}">
	<div class="service-header">
		<h3>{service.Service}</h3>
		<span class="status-badge {statusClass}">
			{statusIcon} {statusName}
		</span>
	</div>
	<div class="service-body">
		<div class="service-metric">
			<span class="metric-label">Last Check:</span>
			<span class="metric-value">{formatTime(service.TS)}</span>
		</div>
		<div class="service-metric">
			<span class="metric-label">Duration:</span>
			<span class="metric-value">{service.DurationMS}ms</span>
		</div>
		{#if metrics}
			<div class="service-metric">
				<span class="metric-label">Metrics:</span>
				<span class="metric-value">{metrics}</span>
			</div>
		{/if}
		<div class="service-output">{outputText}</div>
	</div>
</div>

<style>
	.service-card {
		background: var(--bg-secondary);
		border: 1px solid var(--border-color);
		border-radius: 8px;
		overflow: hidden;
		transition: transform 0.2s, box-shadow 0.2s;
	}

	.service-card:hover {
		box-shadow: 0 4px 12px rgba(0, 0, 0, 0.3);
		transform: translateY(-2px);
	}

	.service-card.status-0 {
		border-top: 3px solid var(--success);
	}

	.service-card.status-1 {
		border-top: 3px solid var(--warning);
	}

	.service-card.status-2 {
		border-top: 3px solid var(--error);
	}

	.service-card.status-3 {
		border-top: 3px solid var(--unknown);
	}

	.service-header {
		align-items: center;
		background: var(--bg-tertiary);
		display: flex;
		justify-content: space-between;
		padding: 12px 15px;
	}

	.service-header h3 {
		font-size: 1.1rem;
		margin: 0;
	}

	.status-badge {
		border-radius: 4px;
		font-size: 0.875rem;
		font-weight: 600;
		padding: 4px 8px;
		text-transform: uppercase;
	}

	.status-badge.ok {
		background: var(--success);
		color: white;
	}

	.status-badge.warning {
		background: var(--warning);
		color: black;
	}

	.status-badge.critical {
		background: var(--error);
		color: white;
	}

	.status-badge.unknown {
		background: var(--unknown);
		color: white;
	}

	.service-body {
		padding: 15px;
	}

	.service-metric {
		display: flex;
		justify-content: space-between;
		margin-bottom: 8px;
	}

	.metric-label {
		color: var(--text-tertiary);
		font-size: 0.875rem;
	}

	.metric-value {
		color: var(--text-secondary);
		font-family: monospace;
		font-size: 0.875rem;
	}

	.service-output {
		background: var(--bg-primary);
		border-radius: 4px;
		color: var(--text-secondary);
		font-family: monospace;
		font-size: 0.875rem;
		margin-top: 10px;
		padding: 8px;
		word-break: break-word;
	}
</style>
