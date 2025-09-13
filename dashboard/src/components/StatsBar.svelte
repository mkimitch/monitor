<script>
	export let stats = {};
</script>

<div class="stats-bar">
	<div class="stat-card">
		<span class="stat-label">Services</span>
		<span class="stat-value">{stats.total_services || 0}</span>
	</div>
	<div class="stat-card ok">
		<span class="stat-label">OK</span>
		<span class="stat-value">{stats.ok_count || 0}</span>
	</div>
	<div class="stat-card warning">
		<span class="stat-label">Warning</span>
		<span class="stat-value">{stats.warning_count || 0}</span>
	</div>
	<div class="stat-card critical">
		<span class="stat-label">Critical</span>
		<span class="stat-value">{stats.critical_count || 0}</span>
	</div>
	<div class="stat-card unknown">
		<span class="stat-label">Unknown</span>
		<span class="stat-value">{stats.unknown_count || 0}</span>
	</div>
</div>

<style>
	.stats-bar {
		display: grid;
		gap: 15px;
		grid-template-columns: repeat(auto-fit, minmax(150px, 1fr));
	}

	.stat-card {
		background: var(--bg-secondary);
		border: 1px solid var(--border-color);
		border-radius: 8px;
		display: flex;
		flex-direction: column;
		padding: 15px;
	}

	.stat-card.ok {
		border-color: var(--success);
	}

	.stat-card.warning {
		border-color: var(--warning);
	}

	.stat-card.critical {
		border-color: var(--error);
	}

	.stat-card.unknown {
		border-color: var(--unknown);
	}

	.stat-label {
		color: var(--text-tertiary);
		font-size: 0.875rem;
		text-transform: uppercase;
	}

	.stat-value {
		color: var(--text-primary);
		font-size: 2rem;
		font-weight: bold;
	}
</style>
