<script lang="ts">
	import { onMount } from 'svelte';
	import { goto } from '$app/navigation';
	import { pb } from '$lib/pocketbase';
	import { formatDateTime } from '$lib/utils';

	let events = $state<any[]>([]);
	let loading = $state(false);
	let error = $state<string | undefined>(undefined);

	onMount(() => loadEvents());

	async function loadEvents() {
		if (loading) return;
		loading = true;
		error = undefined;
		try {
			events = (await pb.collection('event').getFullList({
				filter: 'deleted = false',
				sort: '-start_date',
			})) as any[];
		} catch (e: any) {
			error = e.response?.message || e.message || 'Failed to load events';
		} finally {
			loading = false;
		}
	}

	async function softDelete(id: string) {
		if (!confirm('Delete this event?')) return;
		try {
			await pb.collection('event').update(id, { deleted: true });
			await loadEvents();
		} catch (e: any) {
			error = e.response?.message || e.message || 'Failed to delete event';
		}
	}
</script>

<div class="events">
	<h1 class="events__heading">Events</h1>

	<div class="events__actions">
		<a href="/events/new" onclick={(e) => { e.preventDefault(); goto('/events/new'); }} class="events__add-btn">Add Event</a>
	</div>

	<table class="events__table">
		<thead>
			<tr>
				<th>Title</th>
				<th>Start</th>
				<th>End</th>
				<th>Status</th>
				<th>Actions</th>
			</tr>
		</thead>
		<tbody>
			{#each events as e (e.id)}
				<tr class="events__row" onclick={() => goto(`/events/${e.id}`)} role="button" tabindex="0" aria-label="Edit event {e.title}">
					<td>{e.title}</td>
					<td>{formatDateTime(e.start_date)}</td>
					<td>{formatDateTime(e.end_date)}</td>
					<td>{e.status}</td>
					<td>
						<button onclick={(ev) => { ev.preventDefault(); goto(`/events/${e.id}`); }} class="events__edit">Edit</button>
						<button onclick={() => softDelete(e.id)} class="events__delete">Delete</button>
					</td>
				</tr>
			{/each}
		</tbody>
	</table>

	{#if events.length === 0}
		<p class="events__empty">No events yet. <a href="/events/new" class="events__add-link">Add Event</a></p>
	{/if}
</div>

<style>
	.events {
		max-width: 72rem;
		margin: 0 auto;
		padding: 1.5rem;
	}

	.events__heading {
		font-size: 1.5rem;
		font-weight: 500;
		color: var(--text-main);
		margin-bottom: 1rem;
	}

	.events__actions {
		display: flex;
		justify-content: flex-end;
		margin-bottom: 1rem;
	}

	.events__add-btn {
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

	.events__add-btn:hover {
		background-color: var(--indigo-hover);
	}

	.events__table {
		width: 100%;
		border-collapse: collapse;
		font-size: 0.875rem;
		background-color: var(--bg-panel);
		border: 1px solid var(--border-main);
		border-radius: 0.5rem;
		overflow: hidden;
	}

	.events__table th {
		padding: 0.75rem 1rem;
		text-align: left;
		background-color: var(--bg-panel-hover);
		color: var(--text-muted);
		font-size: 0.75rem;
		font-weight: 600;
		text-transform: uppercase;
	}

	.events__table td {
		padding: 0.75rem 1rem;
		border-bottom: 1px solid var(--border-main);
		color: var(--text-main);
	}

	.events__table tr:last-child td {
		border-bottom: none;
	}

	.events__edit {
		color: var(--indigo-main);
		text-decoration: none;
		margin-right: 0.5rem;
	}

	.events__delete {
		color: var(--red-main);
		background: none;
		border: none;
		cursor: pointer;
		font-size: 0.875rem;
	}

	.events__empty {
		text-align: center;
		color: var(--text-muted);
		font-size: 0.875rem;
		margin-top: 2rem;
	}
</style>