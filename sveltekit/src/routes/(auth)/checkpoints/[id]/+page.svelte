<script lang="ts">
	import { page } from '$app/state';
	import { onMount } from 'svelte';
	import { goto } from '$app/navigation';
	import { pb } from '$lib/pocketbase';

	let pending = $state(false);
	let error = $state<string | undefined>(undefined);

	let id = $derived(page.params.id);
	let checkpoint: any = null;

	let preparations = $state<any[]>([]);
	let preparationId = $state('');
	let targetPercent = $state('');
	let datum = $state('');
	let achieved = $state(false);

	onMount(async () => {
		try {
			preparations = (await pb.collection('preparation').getFullList({
				filter: 'deleted = false',
				expand: 'course',
			})) as any[];
		} catch (e: any) {
			error = e.response?.message || e.message || 'Failed to load preparations';
		}
		if (!id) return;
		try {
			checkpoint = await pb.collection('checkpoint').getOne(id);
			preparationId = checkpoint.preparation ?? '';
			targetPercent = String(checkpoint.target_percent ?? '');
			datum = checkpoint.datum ?? '';
			achieved = checkpoint.achieved ?? false;
		} catch (e: any) {
			error = e.response?.message || e.message || 'Failed to load checkpoint';
		}
	});

	async function updateCheckpoint(e: SubmitEvent) {
		e.preventDefault();
		pending = true;
		error = undefined;
		try {
			await pb.collection('checkpoint').update(id!, {
				preparation: preparationId || undefined,
				target_percent: parseFloat(targetPercent),
				datum,
				achieved,
			});
			await goto('/calendar/checkpoints');
		} catch (e: any) {
			error = e.response?.message || e.message || 'Failed to update checkpoint';
		} finally {
			pending = false;
		}
	}

	async function softDeleteCheckpoint() {
		if (!confirm('Delete this checkpoint?')) return;
		try {
			await pb.collection('checkpoint').update(id!, { deleted: true });
			await goto('/calendar/checkpoints');
		} catch (e: any) {
			error = e.response?.message || e.message || 'Failed to delete checkpoint';
		}
	}
</script>

<div class="checkpoints">
	<h1 class="checkpoints__heading">Edit Checkpoint</h1>

	{#if error}<p class="checkpoints__form-error">{error}</p>{/if}

	{#if checkpoint}
		<form onsubmit={updateCheckpoint} class="checkpoints__form">
			<div class="checkpoints__form-group">
				<label class="checkpoints__form-label">Preparation</label>
				<select class="checkpoints__form-select" bind:value={preparationId}>
					<option value="">Select preparation...</option>
					{#each preparations as p}
						<option value={p.id}>
							{p.expand?.course?.title || p.expand?.course?.name || p.course}
						</option>
					{/each}
				</select>
			</div>
			<div class="checkpoints__form-group">
				<label class="checkpoints__form-label">Target percent</label>
				<input type="number" class="checkpoints__form-input" bind:value={targetPercent} min="0" max="100" />
			</div>
			<div class="checkpoints__form-group">
				<label class="checkpoints__form-label">Datum</label>
				<input type="date" class="checkpoints__form-input" bind:value={datum} />
			</div>
			<div class="checkpoints__form-group">
				<label class="checkpoints__form-label">Achieved</label>
				<input type="checkbox" bind:checked={achieved} />
			</div>
			<div class="checkpoints__form-actions">
				<button type="submit" class="checkpoints__form-submit"
					>{#if pending}Saving...{:else}Save{/if}</button
				>
				<a href="/calendar/checkpoints" onclick={(ev) => { ev.preventDefault(); goto('/calendar/checkpoints'); }} class="checkpoints__cancel">Cancel</a>
				<button type="button" onclick={softDeleteCheckpoint} class="checkpoints__delete-btn">Delete</button>
			</div>
		</form>
	{:else}
		<p class="checkpoints__empty">Loading checkpoint…</p>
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

	.checkpoints__form {
		background-color: var(--bg-panel);
		padding: 1.5rem;
		border-radius: 0.5rem;
		border: 1px solid var(--border-main);
	}

	.checkpoints__form-group {
		margin-bottom: 1rem;
	}

	.checkpoints__form-label {
		display: block;
		font-size: 0.875rem;
		font-weight: 500;
		color: var(--text-main);
		margin-bottom: 0.25rem;
	}

	.checkpoints__form-input {
		width: 100%;
		padding: 0.5rem 0.75rem;
		background-color: var(--bg-input);
		border: 1px solid var(--border-main);
		border-radius: 0.375rem;
		color: var(--text-main);
		font-size: 0.875rem;
	}

	.checkpoints__form-select {
		width: 100%;
		padding: 0.5rem 0.75rem;
		background-color: var(--bg-input);
		border: 1px solid var(--border-main);
		border-radius: 0.375rem;
		color: var(--text-main);
		font-size: 0.875rem;
		cursor: pointer;
	}

	.checkpoints__form-actions {
		display: flex;
		gap: 0.5rem;
		margin-top: 1rem;
	}

	.checkpoints__form-submit {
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

	.checkpoints__form-submit:hover {
		background-color: var(--indigo-hover);
	}

	.checkpoints__cancel {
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

	.checkpoints__cancel:hover {
		background-color: var(--border-main);
		color: var(--text-main);
	}

	.checkpoints__delete-btn {
		padding: 0.75rem;
		background-color: var(--bg-panel-hover);
		color: var(--red-main);
		border: none;
		border-radius: 0.375rem;
		font-size: 0.875rem;
		font-weight: 500;
		cursor: pointer;
	}

	.checkpoints__delete-btn:hover {
		background-color: var(--red-main);
		color: white;
	}

	.checkpoints__form-error {
		color: var(--red-main);
		font-size: 0.875rem;
		margin-top: 0.5rem;
	}

	.checkpoints__empty {
		text-align: center;
		color: var(--text-muted);
		font-size: 0.875rem;
		margin-top: 2rem;
	}
</style>