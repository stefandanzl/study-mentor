<script lang="ts">
	import { onMount } from 'svelte';
	import { goto } from '$app/navigation';
	import { pb } from '$lib/pocketbase';

	let checkpoints = $state<any[]>([]);
	let loading = $state(false);
	let error = $state<string | undefined>(undefined);

	onMount(() => loadCheckpoints());

	async function loadCheckpoints() {
		if (loading) return;
		loading = true;
		error = undefined;
		try {
			checkpoints = (await pb.collection('checkpoint').getFullList({
				filter: 'deleted = false',
				expand: 'preparation',
				sort: '-datum',
			})) as any[];
		} catch (e: any) {
			error = e.response?.message || e.message || 'Failed to load checkpoints';
		} finally {
			loading = false;
		}
	}

	async function softDelete(id: string) {
		if (!confirm('Delete this checkpoint?')) return;
		try {
			await pb.collection('checkpoint').update(id, { deleted: true });
			await loadCheckpoints();
		} catch (e: any) {
			error = e.response?.message || e.message || 'Failed to delete checkpoint';
		}
	}
</script>

<div class="checkpoints">
	<h1 class="checkpoints__heading">Checkpoints</h1>

	<div class="checkpoints__actions">
		<a href="/calendar/checkpoints/new" onclick={(e) => { e.preventDefault(); goto('/calendar/checkpoints/new'); }} class="checkpoints__add-btn">Add Checkpoint</a>
	</div>

	<table class="checkpoints__table">
		<thead>
			<tr>
				<th>Preparation</th>
				<th>Target %</th>
				<th>Datum</th>
				<th>Achieved</th>
				<th>Actions</th>
			</tr>
		</thead>
		<tbody>
			{#each checkpoints as c (c.id)}
				<tr class="checkpoints__row" onclick={() => goto(`/preparations/${c.preparation}`)} role="button" tabindex="0">
					<td>{c.expand?.preparation?.course?.title || c.preparation?.course || '-'}</td>
					<td>{c.target_percent}%</td>
					<td>{c.datum}</td>
					<td>{c.achieved ? 'Yes' : 'No'}</td>
					<td>
						<button onclick={(ev) => { ev.preventDefault(); shiftCheckpoint(c.id, -1); }} class="checkpoints__action">-1 day</button>
						<button onclick={(ev) => { ev.preventDefault(); shiftCheckpoint(c.id, +1); }} class="checkpoints__action">+1 day</button>
						<button onclick={() => softDelete(c.id)} class="checkpoints__delete">Delete</button>
					</td>
				</tr>
			{/each}
		</tbody>
	</table>

	{#if checkpoints.length === 0}
		<p class="checkpoints__empty">No checkpoints yet. Add one above.</p>
	{/if}
</div>

<style>
	.checkpoints {
		max-width: 72rem;
		margin: 0 auto;
		padding: 1.5rem;
	}

	.checkpoints__heading {
		font-size: 1.5rem;
		font-weight: 500;
		color: var(--text-main);
		margin-bottom: 1rem;
	}

	.checkpoints__actions {
		display: flex;
		justify-content: flex-end;
		margin-bottom: 1rem;
	}

	.checkpoints__add-btn {
		padding: 0.5rem 1rem;
		background-color: var(--indigo-main);
		color: white;
		border: none;
		border-radius: 0.375rem;
		font-size: 0.875rem;
		font-weight: 500;
		cursor: pointer;
		text-decoration: none;
	}

	.checkpoints__add-btn:hover {
		background-color: var(--indigo-hover);
	}

	.checkpoints__table {
		width: 100%;
		border-collapse: collapse;
		font-size: 0.875rem;
		background-color: var(--bg-panel);
		border: 1px solid var(--border-main);
		border-radius: 0.5rem;
		overflow: hidden;
	}

	.checkpoints__table th {
		padding: 0.75rem 1rem;
		text-align: left;
		background-color: var(--bg-panel-hover);
		color: var(--text-muted);
		font-size: 0.75rem;
		font-weight: 600;
		text-transform: uppercase;
	}

	.checkpoints__table td {
		padding: 0.75rem 1rem;
		border-bottom: 1px solid var(--border-main);
		color: var(--text-main);
	}

	.checkpoints__table tr:last-child td {
		border-bottom: none;
	}

	.checkpoints__edit {
		color: var(--indigo-main);
		text-decoration: none;
		margin-right: 0.5rem;
	}

	.checkpoints__delete {
		color: var(--red-main);
		background: none;
		border: none;
		cursor: pointer;
		font-size: 0.875rem;
	}

	.checkpoints__empty {
		text-align: center;
		color: var(--text-muted);
		font-size: 0.875rem;
		margin-top: 2rem;
	}
</style>