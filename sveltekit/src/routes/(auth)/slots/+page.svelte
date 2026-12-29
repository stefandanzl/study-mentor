<script lang="ts">
	import { onMount } from 'svelte';
	import { goto } from '$app/navigation';
	import { pb } from '$lib/pocketbase';

	let slots = $state<any[]>([]);
	let loading = $state(false);
	let error = $state<string | undefined>(undefined);

	onMount(() => loadSlots());

	async function loadSlots() {
		if (loading) return;
		loading = true;
		error = undefined;
		try {
			slots = (await pb.collection('rotation_slot').getFullList({
				filter: 'deleted = false',
				sort: '-datum',
			})) as any[];
		} catch (e: any) {
			error = e.response?.message || e.message || 'Failed to load rotation slots';
		} finally {
			loading = false;
		}
	}

	async function softDelete(id: string) {
		if (!confirm('Delete this slot?')) return;
		try {
			await pb.collection('rotation_slot').update(id, { deleted: true });
			await loadSlots();
		} catch (e: any) {
			error = e.response?.message || e.message || 'Failed to delete slot';
		}
	}
</script>

<div class="slots">
	<h1 class="slots__heading">Rotation Slots</h1>

	<div class="slots__actions">
		<a href="/slots/new" onclick={(e) => { e.preventDefault(); goto('/slots/new'); }} class="slots__add-btn">Add Slot</a>
	</div>

	<table class="slots__table">
		<thead>
			<tr>
				<th>Datum</th>
				<th>Slot</th>
				<th>Course</th>
				<th>Gesperrt</th>
				<th>Actions</th>
			</tr>
		</thead>
		<tbody>
			{#each slots as s (s.id)}
				<tr>
					<td>{s.datum}</td>
					<td>{s.slot}</td>
					<td>{s.course ?? '-'}</td>
					<td>{s.gesperrt ? 'Yes' : 'No'}</td>
					<td>
						<a href={`/slots/${s.id}`} onclick={(ev) => { ev.preventDefault(); goto(`/slots/${s.id}`); }} class="slots__edit">Edit</a>
						<button onclick={() => softDelete(s.id)} class="slots__delete">Delete</button>
					</td>
				</tr>
			{/each}
		</tbody>
	</table>

	{#if slots.length === 0}
		<p class="slots__empty">No rotation slots yet. Add one above.</p>
	{/if}
</div>

<style>
	.slots {
		max-width: 72rem;
		margin: 0 auto;
		padding: 1.5rem;
	}

	.slots__heading {
		font-size: 1.5rem;
		font-weight: 500;
		color: var(--text-main);
		margin-bottom: 1rem;
	}

	.slots__actions {
		display: flex;
		justify-content: flex-end;
		margin-bottom: 1rem;
	}

	.slots__add-btn {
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

	.slots__add-btn:hover {
		background-color: var(--indigo-hover);
	}

	.slots__table {
		width: 100%;
		border-collapse: collapse;
		font-size: 0.875rem;
		background-color: var(--bg-panel);
		border: 1px solid var(--border-main);
		border-radius: 0.5rem;
		overflow: hidden;
	}

	.slots__table th {
		padding: 0.75rem 1rem;
		text-align: left;
		background-color: var(--bg-panel-hover);
		color: var(--text-muted);
		font-size: 0.75rem;
		font-weight: 600;
		text-transform: uppercase;
	}

	.slots__table td {
		padding: 0.75rem 1rem;
		border-bottom: 1px solid var(--border-main);
		color: var(--text-main);
	}

	.slots__table tr:last-child td {
		border-bottom: none;
	}

	.slots__edit {
		color: var(--indigo-main);
		text-decoration: none;
		margin-right: 0.5rem;
	}

	.slots__delete {
		color: var(--red-main);
		background: none;
		border: none;
		cursor: pointer;
		font-size: 0.875rem;
	}

	.slots__empty {
		text-align: center;
		color: var(--text-muted);
		font-size: 0.875rem;
		margin-top: 2rem;
	}
</style>