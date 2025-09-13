<script>
	import { filterConfig, serviceGroups } from '../stores/filters.js';
	import { alertConfig } from '../stores/alerts.js';
	
	const statusOptions = [
		{ value: 0, label: 'OK', color: 'var(--success)' },
		{ value: 1, label: 'Warning', color: 'var(--warning)' },
		{ value: 2, label: 'Critical', color: 'var(--error)' },
		{ value: 3, label: 'Unknown', color: 'var(--unknown)' }
	];
	
	$: allGroups = Object.keys($serviceGroups);
</script>

<div class="filter-controls">
	<div class="filter-section">
		<label>Search</label>
		<input 
			type="text" 
			placeholder="Search services..."
			bind:value={$filterConfig.searchTerm}
		/>
	</div>
	
	<div class="filter-section">
		<label>Groups</label>
		<div class="chip-group">
			{#each allGroups as group}
				<button
					class="chip"
					class:active={$filterConfig.selectedGroups.includes(group)}
					on:click={() => {
						if ($filterConfig.selectedGroups.includes(group)) {
							$filterConfig.selectedGroups = $filterConfig.selectedGroups.filter(g => g !== group);
						} else {
							$filterConfig.selectedGroups = [...$filterConfig.selectedGroups, group];
						}
					}}
				>
					{group}
				</button>
			{/each}
		</div>
	</div>
	
	<div class="filter-section">
		<label>Status</label>
		<div class="chip-group">
			{#each statusOptions as status}
				<button
					class="chip status-chip"
					class:active={$filterConfig.selectedStatuses.includes(status.value)}
					style="--chip-color: {status.color}"
					on:click={() => {
						if ($filterConfig.selectedStatuses.includes(status.value)) {
							$filterConfig.selectedStatuses = $filterConfig.selectedStatuses.filter(s => s !== status.value);
						} else {
							$filterConfig.selectedStatuses = [...$filterConfig.selectedStatuses, status.value];
						}
					}}
				>
					{status.label}
				</button>
			{/each}
		</div>
	</div>
	
	<div class="filter-section">
		<label>Sort</label>
		<select bind:value={$filterConfig.sortBy}>
			<option value="name">Name</option>
			<option value="status">Status</option>
			<option value="lastCheck">Last Check</option>
		</select>
		<button 
			class="sort-direction"
			on:click={() => $filterConfig.sortDirection = $filterConfig.sortDirection === 'asc' ? 'desc' : 'asc'}
		>
			{$filterConfig.sortDirection === 'asc' ? '↑' : '↓'}
		</button>
	</div>
	
	<div class="filter-section">
		<label>Alerts</label>
		<div class="alert-controls">
			<label class="checkbox">
				<input type="checkbox" bind:checked={$alertConfig.enabled} />
				<span>Enable Alerts</span>
			</label>
			<label class="checkbox">
				<input type="checkbox" bind:checked={$alertConfig.criticalSound} />
				<span>Critical Sound</span>
			</label>
			<label class="checkbox">
				<input type="checkbox" bind:checked={$alertConfig.warningSound} />
				<span>Warning Sound</span>
			</label>
			<label class="slider-label">
				<span>Volume</span>
				<input type="range" min="0" max="1" step="0.1" bind:value={$alertConfig.volume} />
				<span>{Math.round($alertConfig.volume * 100)}%</span>
			</label>
		</div>
	</div>
</div>

<style>
	.filter-controls {
		background: var(--bg-secondary);
		border: 1px solid var(--border-color);
		border-radius: 8px;
		display: flex;
		flex-wrap: wrap;
		gap: 20px;
		margin-bottom: 20px;
		padding: 15px;
	}
	
	.filter-section {
		display: flex;
		flex-direction: column;
		gap: 8px;
		min-width: 150px;
	}
	
	.filter-section label {
		color: var(--text-tertiary);
		font-size: 0.875rem;
		text-transform: uppercase;
	}
	
	input[type="text"], select {
		background: var(--bg-tertiary);
		border: 1px solid var(--border-color);
		border-radius: 4px;
		color: var(--text-primary);
		padding: 6px 10px;
	}
	
	.chip-group {
		display: flex;
		flex-wrap: wrap;
		gap: 8px;
	}
	
	.chip {
		background: var(--bg-tertiary);
		border: 1px solid var(--border-color);
		border-radius: 16px;
		color: var(--text-secondary);
		cursor: pointer;
		font-size: 0.875rem;
		padding: 4px 12px;
		transition: all 0.2s;
	}
	
	.chip:hover {
		background: var(--border-color);
	}
	
	.chip.active {
		background: var(--success);
		border-color: var(--success);
		color: white;
	}
	
	.status-chip.active {
		background: var(--chip-color);
		border-color: var(--chip-color);
	}
	
	.sort-direction {
		background: var(--bg-tertiary);
		border: 1px solid var(--border-color);
		border-radius: 4px;
		color: var(--text-primary);
		cursor: pointer;
		font-size: 1.2rem;
		padding: 4px 8px;
	}
	
	.alert-controls {
		display: flex;
		flex-direction: column;
		gap: 8px;
	}
	
	.checkbox {
		align-items: center;
		cursor: pointer;
		display: flex;
		gap: 8px;
	}
	
	.checkbox input {
		cursor: pointer;
	}
	
	.slider-label {
		align-items: center;
		display: flex;
		gap: 8px;
	}
	
	.slider-label input[type="range"] {
		flex: 1;
	}
</style>
