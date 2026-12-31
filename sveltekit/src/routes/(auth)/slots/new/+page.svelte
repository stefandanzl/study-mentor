<script lang="ts">
	import { onMount } from 'svelte';
	import { goto } from '$app/navigation';
	import { pb } from '$lib/pocketbase';

	let pending = $state(false);
	let error = $state<string | undefined>(undefined);

	let courses = $state<any[]>([]);
	let datum = $state('');
	let slotNumber = $state('');
	let courseId = $state('');
	let gesperrt = $state(false);

	onMount(async () => {
		try {
			courses = (await pb.collection('course').getFullList({
				filter: 'deleted = false',
			})) as any[];
		} catch (e: any) {
			error = e.response?.message || e.message || 'Failed to load courses';
		}
	});

	async function createSlot(e: SubmitEvent) {
		e.preventDefault();
		pending = true;
		error = undefined;
		try {
			await pb.collection('rotation_slot').create({
				datum,
				slot: parseInt(slotNumber, 10),
				course: courseId || undefined,
				gesperrt,
			});
			await goto('/slots');
		} catch (e: any) {
			error = e.response?.message || e.message || 'Failed to create slot';
		} finally {
			pending = false;
		}
	}
</script>

<div class="slots">
	<h1 class="slots__heading">Add Rotation Slot</h1>

	{#if error}<p class="slots__form-error">{error}</p>{/if}

	<form onsubmit={createSlot} class="slots__form">
		<div class="slots__form-group">
			<label class="slots__form-label" for="slotnew-datum">Datum</label>
			<input id="slotnew-datum" type="date" class="slots__form-input" bind:value={datum} />
		</div>
		<div class="slots__form-group">
			<label class="slots__form-label" for="slotnew-number">Slot number</label>
			<input id="slotnew-number" type="number" class="slots__form-input" bind:value={slotNumber} min="1" />
		</div>
		<div class="slots__form-group">
			<label class="slots__form-label" for="slotnew-course">Course</label>
			<select id="slotnew-course" class="slots__form-select" bind:value={courseId}>
				<option value="">Select course...</option>
				{#each courses as c}
					<option value={c.id}>{c.title || c.name || c.id}</option>
				{/each}
			</select>
		</div>
		<div class="slots__form-group">
			<label class="slots__form-label" for="slotnew-gesperrt">Gesperrt</label>
			<input id="slotnew-gesperrt" type="checkbox" bind:checked={gesperrt} />
		</div>
		<button type="submit" class="slots__form-submit"
			>{#if pending}Creating...{:else}Create Slot{/if}</button
		>
	</form>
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

	.slots__form {
		background-color: var(--bg-panel);
		padding: 1.5rem;
		border-radius: 0.5rem;
		border: 1px solid var(--border-main);
	}

	.slots__form-group {
		margin-bottom: 1rem;
	}

	.slots__form-label {
		display: block;
		font-size: 0.875rem;
		font-weight: 500;
		color: var(--text-main);
		margin-bottom: 0.25rem;
	}

	.slots__form-input {
		width: 100%;
		padding: 0.5rem 0.75rem;
		background-color: var(--bg-input);
		border: 1px solid var(--border-main);
		border-radius: 0.375rem;
		color: var(--text-main);
		font-size: 0.875rem;
	}

	.slots__form-select {
		width: 100%;
		padding: 0.5rem 0.75rem;
		background-color: var(--bg-input);
		border: 1px solid var(--border-main);
		border-radius: 0.375rem;
		color: var(--text-main);
		font-size: 0.875rem;
		cursor: pointer;
	}

	.slots__form-submit {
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

	.slots__form-submit:hover {
		background-color: var(--indigo-hover);
	}

	.slots__form-error {
		color: var(--red-main);
		font-size: 0.875rem;
		margin-top: 0.5rem;
	}
</style>