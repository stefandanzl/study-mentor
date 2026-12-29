<script lang="ts">
	import { page } from '$app/state';
	import { onMount } from 'svelte';
	import { goto } from '$app/navigation';
	import { pb } from '$lib/pocketbase';
	import { formatDateTime } from '$lib/utils';

	let pending = $state(false);
	let error = $state<string | undefined>(undefined);

	let event: any = null;

	let title = $state('');
	let start = $state('');
	let end = $state('');
	let description = $state('');
	let status = $state('planned');

	const id = $derived(page.params.id);

	async function loadEvent() {
		if (!id) return;
		event = null;
		pending = true;
		error = undefined;
		try {
			event = await pb.collection('event').getOne(id);
			title = event.title ?? '';
			start = event.start_date ?? '';
			end = event.end_date ?? '';
			description = event.description ?? '';
			status = event.status ?? 'planned';
		} catch (e: any) {
			error = e.response?.message || e.message || 'Failed to load event';
		} finally {
			pending = false;
		}
	}

	$: if (id) loadEvent();

	onMount(() => {
		loadEvent();
	});

	async function updateEvent(e: SubmitEvent) {
		e.preventDefault();
		pending = true;
		error = undefined;
		try {
			await pb.collection('event').update(id!, {
				title,
				start_date: start,
				end_date: end,
				description,
				status,
			});
			await goto('/events');
		} catch (e: any) {
			error = e.response?.message || e.message || 'Failed to update event';
		} finally {
			pending = false;
		}
	}

	async function softDeleteEvent() {
		if (!confirm('Delete this event?')) return;
		try {
			await pb.collection('event').update(id!, { deleted: true });
			await goto('/events');
		} catch (e: any) {
			error = e.response?.message || e.message || 'Failed to delete event';
		}
	}
</script>

<div class="events">
	<h1 class="events__heading">Edit Event</h1>

	{#if error}<p class="events__form-error">{error}</p>{/if}

	{#if event}
		<form onsubmit={updateEvent} class="events__form">
			<div class="events__form-group">
				<label class="events__form-label">Title</label>
				<input type="text" class="events__form-input" bind:value={title} />
			</div>
			<div class="events__form-group">
				<label class="events__form-label">Start date/time</label>
				<input type="datetime-local" class="events__form-input" bind:value={start} />
			</div>
			<div class="events__form-group">
				<label class="events__form-label">End date/time</label>
				<input type="datetime-local" class="events__form-input" bind:value={end} />
			</div>
			<div class="events__form-group">
				<label class="events__form-label">Description</label>
				<textarea class="events__form-textarea" bind:value={description} rows="3"></textarea>
			</div>
			<div class="events__form-group">
				<label class="events__form-label">Status</label>
				<select class="events__form-select" bind:value={status}>
					<option value="planned">Planned</option>
					<option value="ongoing">Ongoing</option>
					<option value="completed">Completed</option>
					<option value="cancelled">Cancelled</option>
				</select>
			</div>
			<div class="events__form-actions">
				<button type="submit" class="events__form-submit"
					>{#if pending}Saving...{:else}Save{/if}</button
				>
				<a href="/events" onclick={(ev) => { ev.preventDefault(); goto('/events'); }} class="events__cancel">Cancel</a>
				<button type="button" onclick={softDeleteEvent} class="events__delete-btn">Delete</button>
			</div>
		</form>
	{:else}
		<p class="events__empty">Loading event…</p>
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

	.events__form {
		background-color: var(--bg-panel);
		padding: 1.5rem;
		border-radius: 0.5rem;
		border: 1px solid var(--border-main);
	}

	.events__form-group {
		margin-bottom: 1rem;
	}

	.events__form-label {
		display: block;
		font-size: 0.875rem;
		font-weight: 500;
		color: var(--text-main);
		margin-bottom: 0.25rem;
	}

	.events__form-input {
		width: 100%;
		padding: 0.5rem 0.75rem;
		background-color: var(--bg-input);
		border: 1px solid var(--border-main);
		border-radius: 0.375rem;
		color: var(--text-main);
		font-size: 0.875rem;
		transition: border-color 0.2s ease;
	}

	.events__form-input:focus {
		outline: none;
		border-color: var(--indigo-main);
	}

	.events__form-textarea {
		width: 100%;
		padding: 0.5rem 0.75rem;
		background-color: var(--bg-input);
		border: 1px solid var(--border-main);
		border-radius: 0.375rem;
		color: var(--text-main);
		font-size: 0.875rem;
		transition: border-color 0.2s ease;
	}

	.events__form-textarea:focus {
		outline: none;
		border-color: var(--indigo-main);
	}

	.events__form-select {
		width: 100%;
		padding: 0.5rem 0.75rem;
		background-color: var(--bg-input);
		border: 1px solid var(--border-main);
		border-radius: 0.375rem;
		color: var(--text-main);
		font-size: 0.875rem;
		cursor: pointer;
	}

	.events__form-actions {
		display: flex;
		gap: 0.5rem;
		margin-top: 1rem;
	}

	.events__form-submit {
		flex: 1;
		padding: 0.75rem;
		background-color: var(--indigo-main);
		color: white;
		border: none;
		border-radius: 0.375rem;
		font-size: 0.875rem;
		font-weight: 500;
		cursor: pointer;
	}

	.events__form-submit:hover {
		background-color: var(--indigo-hover);
	}

	.events__cancel {
		padding: 0.75rem;
		background-color: var(--bg-panel-hover);
		color: var(--text-muted);
		border: none;
		border-radius: 0.375rem;
		font-size: 0.875rem;
		font-weight: 500;
		cursor: pointer;
		text-decoration: none;
	}

	.events__cancel:hover {
		background-color: var(--border-main);
		color: var(--text-main);
	}

	.events__delete-btn {
		padding: 0.75rem;
		background-color: var(--bg-panel-hover);
		color: var(--red-main);
		border: none;
		border-radius: 0.375rem;
		font-size: 0.875rem;
		font-weight: 500;
		cursor: pointer;
	}

	.events__delete-btn:hover {
		background-color: var(--red-main);
		color: white;
	}

	.events__form-error {
		color: var(--red-main);
		font-size: 0.875rem;
		margin-top: 0.5rem;
	}

	.events__empty {
		text-align: center;
		color: var(--text-muted);
		font-size: 0.875rem;
		margin-top: 2rem;
	}
</style>