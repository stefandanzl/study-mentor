<script lang="ts">
	import { page } from '$app/state';
	import { onMount } from 'svelte';
	import { goto } from '$app/navigation';
	import { pb } from '$lib/pocketbase';

	let pending = $state(false);
	let error = $state<string | undefined>(undefined);

	let slot: any = null;

	let datum = $state('');
	let slotNumber = $state('');
	let courseId = $state('');
	let gesperrt = $state(false);

	const id = $derived(page.params.id);

	onMount(async () => {
		if (!id) return;
		try {
			slot = await pb.collection('rotation_slot').getOne(id);
			datum = slot.datum ?? '';
			slotNumber = String(slot.slot ?? '');
			courseId = slot.course ?? '';
			gesperrt = slot.gesperrt ?? false;
		} catch (e: any) {
			error = e.response?.message || e.message || 'Failed to load slot';
		}
	});

	async function updateSlot(e: SubmitEvent) {
		e.preventDefault();
		pending = true;
		error = undefined;
		try {
			await pb.collection('rotation_slot').update(id!, {
				datum,
				slot: parseInt(slotNumber, 10),
				course: courseId || undefined,
				gesperrt,
			});
			await goto('/slots');
		} catch (e: any) {
			error = e.response?.message || e.message || 'Failed to update slot';
		} finally {
			pending = false;
		}
	}

	async function softDeleteSlot() {
		if (!confirm('Delete this slot?')) return;
		try {
			await pb.collection('rotation_slot').update(id!, { deleted: true });
			await goto('/slots');
		} catch (e: any) {
			error = e.response?.message || e.message || 'Failed to delete slot';
		}
	}
</script>

<div class="slots">
	<h1 class="slots__heading">Edit Rotation Slot</h1>

	{#if error}<p class="slots__form-error">{error}</p>{/if}

	{#if slot}
		<form onsubmit={updateSlot} class="slots__form">
			<div class="slots__form-group">
				<label class="slots__form-label" for="slot-datum">Datum</label>
				<input id="slot-datum" type="date" class="slots__form-input" bind:value={datum} />
			</div>
			<div class="slots__form-group">
				<label class="slots__form-label" for="slot-number">Slot number</label>
				<input id="slot-number" type="number" class="slots__form-input" bind:value={slotNumber} min="1" />
			</div>
			<div class="slots__form-group">
				<label class="slots__form-label" for="slot-course">Course</label>
				<input id="slot-course" type="text" class="slots__form-input" bind:value={courseId} />
			</div>
			<div class="slots__form-group">
				<label class="slots__form-label" for="slot-gesperrt">Gesperrt</label>
				<input id="slot-gesperrt" type="checkbox" bind:checked={gesperrt} />
			</div>
			<div class="slots__form-actions">
				<button type="submit" class="slots__form-submit"
					>{#if pending}Saving...{:else}Save{/if}</button
				>
				<a href="/slots" onclick={(ev) => { ev.preventDefault(); goto('/slots'); }} class="slots__cancel">Cancel</a>
				<button type="button" onclick={softDeleteSlot} class="slots__delete-btn">Delete</button>
			</div>
		</form>
	{:else}
		<p class="slots__empty">Loading slot…</p>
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

	.slots__form {
		background-color: var(--bg-panel);
		padding: 1.5rem;
		border-radius: 0.5rem;
		border: 1px solid var(--border-main);
	}

	.slots__form-group {
		margin-bottom: 1rem;
		display: flex;
		align-items: center;
		gap: 0.5rem;
	}

	.slots__form-group label {
		display: block;
		font-size: 0.875rem;
		font-weight: 500;
		color: var(--text-main);
		margin-bottom: 0;
		min-width: 100px;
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

	.slots__form-actions {
		display: flex;
		gap: 0.5rem;
		margin-top: 1rem;
	}

	.slots__form-submit {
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

	.slots__form-submit:hover {
		background-color: var(--indigo-hover);
	}

	.slots__cancel {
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

	.slots__cancel:hover {
		background-color: var(--border-main);
		color: var(--text-main);
	}

	.slots__delete-btn {
		padding: 0.75rem;
		background-color: var(--bg-panel-hover);
		color: var(--red-main);
		border: none;
		border-radius: 0.375rem;
		font-size: 0.875rem;
		font-weight: 500;
		cursor: pointer;
	}

	.slots__delete-btn:hover {
		background-color: var(--red-main);
		color: white;
	}

	.slots__form-error {
		color: var(--red-main);
		font-size: 0.875rem;
		margin-top: 0.5rem;
	}

	.slots__empty {
		text-align: center;
		color: var(--text-muted);
		font-size: 0.875rem;
		margin-top: 2rem;
	}
</style>