<script lang="ts">
	import { onMount } from 'svelte';
	import { goto } from '$app/navigation';
	import { pb } from '$lib/pocketbase';
	import { formatDateTime } from '$lib/utils';

	let pending = $state(false);
	let error = $state<string | undefined>(undefined);

	let title = $state('');
	let start = $state('');
	let end = $state('');
	let description = $state('');
	let status = $state('planned');

	onMount(() => {
		status = 'planned';
	});

	async function createEvent(e: SubmitEvent) {
		e.preventDefault();
		pending = true;
		error = undefined;
		try {
			await pb.collection('event').create({
				title,
				start_date: start,
				end_date: end,
				description,
				status,
			});
			title = start = end = description = '';
			status = 'planned';
			await goto('/events');
		} catch (e: any) {
			error = e.response?.message || e.message || 'Failed to create event';
		} finally {
			pending = false;
		}
	}
</script>

<div class="events">
	<h1 class="events__heading">Add Event</h1>

	{#if error}<p class="events__form-error">{error}</p>{/if}

	<form onsubmit={createEvent} class="events__form">
		<div class="events__form-group">
			<label class="events__form-label" for="new-event-title">Title</label>
			<input id="new-event-title" type="text" class="events__form-input" bind:value={title} />
		</div>
		<div class="events__form-group">
			<label class="events__form-label" for="new-event-start">Start date/time</label>
			<input id="new-event-start" type="datetime-local" class="events__form-input" bind:value={start} />
		</div>
		<div class="events__form-group">
			<label class="events__form-label" for="new-event-end">End date/time</label>
			<input id="new-event-end" type="datetime-local" class="events__form-input" bind:value={end} />
		</div>
		<div class="events__form-group">
			<label class="events__form-label" for="new-event-description">Description</label>
			<textarea id="new-event-description" class="events__form-textarea" bind:value={description} rows="3"></textarea>
		</div>
		<div class="events__form-group">
			<label class="events__form-label" for="new-event-status">Status</label>
			<select id="new-event-status" class="events__form-select" bind:value={status}>
				<option value="planned">Planned</option>
				<option value="ongoing">Ongoing</option>
				<option value="completed">Completed</option>
				<option value="cancelled">Cancelled</option>
			</select>
		</div>
		<button type="submit" class="events__form-submit"
			>{#if pending}Creating...{:else}Create Event{/if}</button
		>
	</form>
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

	.events__form-submit {
		width: 100%;
		padding: 0.75rem;
		background-color: var(--indigo-main);
		color: white;
		border: none;
		border-radius: 0.375rem;
		font-size: 0.875rem;
		font-weight: 500;
		cursor: pointer;
		margin-top: 1rem;
	}

	.events__form-submit:hover {
		background-color: var(--indigo-hover);
	}

	.events__form-error {
		color: var(--red-main);
		font-size: 0.875rem;
		margin-top: 0.5rem;
	}
</style>