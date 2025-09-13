<script>
	import { serviceDependencies, dependencyHealth } from '../stores/dependencies.js';
	import { services } from '../stores/data.js';
	
	$: serviceStates = $services.reduce((acc, s) => {
		acc[s.Service] = s.State;
		return acc;
	}, {});
	
	function getStateColor(state) {
		switch(state) {
			case 0: return 'var(--success)';
			case 1: return 'var(--warning)';
			case 2: return 'var(--error)';
			default: return 'var(--unknown)';
		}
	}
</script>

<div class="dependency-map">
	<h3>Service Dependencies</h3>
	<div class="dependency-grid">
		{#each Object.entries($dependencyHealth) as [service, info]}
			<div class="dependency-item">
				<div class="service-name" style="color: {getStateColor(serviceStates[service])}">
					{service}
				</div>
				<div class="dependency-info">
					{#if info.directDependencies.length > 0}
						<div class="depends-on">
							<span class="label">Depends on:</span>
							{#each info.directDependencies as dep}
								<span class="dep-badge" style="background: {getStateColor(serviceStates[dep])}">
									{dep}
								</span>
							{/each}
						</div>
					{/if}
					{#if info.cascadeImpact.length > 0}
						<div class="impacts">
							<span class="label">Impacts:</span>
							{#each info.cascadeImpact as impact}
								<span class="impact-badge">
									{impact}
								</span>
							{/each}
						</div>
					{/if}
				</div>
			</div>
		{/each}
	</div>
</div>

<style>
	.dependency-map {
		background: var(--bg-secondary);
		border: 1px solid var(--border-color);
		border-radius: 8px;
		padding: 20px;
	}
	
	.dependency-map h3 {
		color: var(--text-primary);
		margin-bottom: 15px;
	}
	
	.dependency-grid {
		display: grid;
		gap: 15px;
		grid-template-columns: repeat(auto-fill, minmax(300px, 1fr));
	}
	
	.dependency-item {
		background: var(--bg-tertiary);
		border-radius: 6px;
		padding: 12px;
	}
	
	.service-name {
		font-size: 1.1rem;
		font-weight: 600;
		margin-bottom: 8px;
	}
	
	.dependency-info {
		display: flex;
		flex-direction: column;
		gap: 8px;
	}
	
	.depends-on, .impacts {
		align-items: center;
		display: flex;
		flex-wrap: wrap;
		gap: 6px;
	}
	
	.label {
		color: var(--text-tertiary);
		font-size: 0.875rem;
	}
	
	.dep-badge, .impact-badge {
		border-radius: 12px;
		color: white;
		font-size: 0.75rem;
		padding: 2px 8px;
	}
	
	.dep-badge {
		font-weight: 600;
	}
	
	.impact-badge {
		background: var(--border-color);
	}
</style>
