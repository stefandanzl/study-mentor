<script lang="ts">
	import { onMount } from 'svelte';
	import { goto } from '$app/navigation';
	import { pb } from '$lib/pocketbase';

	let pending = $state(false);
	let error = $state<string | undefined>(undefined);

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
	});

	async function createCheckpoint(e: SubmitEvent) {
		e.preventDefault();
		pending = true;
		error = undefined;
		try {
			await pb.collection('checkpoint').create({
				preparation: preparationId,
				target_percent: parseFloat(targetPercent),
				datum,
				achieved,
			});
			await goto('/calendar/checkpoints');
		} catch (e: any) {
			error = e.response?.message || e.message || 'Failed to create checkpoint';
		} finally {
			pending = false;
		}
	}
</script>

<div class="checkpoints">
	<h1 class="checkpoints__heading">Add Checkpoint</h1>

	{#if error}<p class="checkpoints__form-error">{error}</p>{/if}

	<form onsubmit={createCheckpoint} class="checkpoints__form">
		<div class="checkpoints__form-group">
			<label class="checkpoints__form-label" for="cpnew-preparation">Preparation</label>
			<select id="cpnew-preparation" class="checkpoints__form-select" bind:value={preparationId}>
				<option value="">Select preparation...</option>
				{#each preparations as p}
					<option value={p.id}>
						{p.expand?.course?.title || p.expand?.course?.name || p.course}
					</option>
				{/each}
			</select>
		</div>
		<div class="checkpoints__form-group">
			<label class="checkpoints__form-label" for="cpnew-target">Target percent</label>
			<input id="cpnew-target" type="number" class="checkpoints__form-input" bind:value={targetPercent} min="0" max="100" />
		</div>
		<div class="checkpoints__form-group">
			<label class="checkpoints__form-label" for="cpnew-datum">Datum</label>
			<input id="cpnew-datum" type="date" class="checkpoints__form-input" bind:value={datum} />
		</div>
		<div class="checkpoints__form-group">
			<label class="checkpoints__form-label" for="cpnew-achieved">Achieved</label>
			<input id="cpnew-achieved" type="checkbox" bind:checked={achieved} />
		</div>
		<button type="submit" class="checkpoints__form-submit"
			>{#if pending}Creating...{:else}Create Checkpoint{/if}</button
		>
	</form>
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

	.checkpoints__form-submit {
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

	.checkpoints__form-submit:hover {
		background-color: var(--indigo-hover);
	}

	.checkpoints__form-error {
		color: var(--red-main);
		font-size: 0.875rem;
		margin-top: 0.5rem;
	}
</style>