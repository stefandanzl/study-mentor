<script lang="ts">
	import { page } from '$app/state';
	import { onMount } from 'svelte';
	import { goto } from '$app/navigation';
	import { pb } from '$lib/pocketbase';
	import { toDateInput, toIsoFromLocal } from '$lib/utils';

	let pending = $state(false);
	let error = $state<string | undefined>(undefined);

	let id = $derived(page.params.id);
	let event = $state<any>(null);

	let courses = $state<any[]>([]);
	let courseId = $state('');
	let start = $state('');
	let end = $state('');
	let register = $state('');
	let drop = $state('');
	let location = $state('');
	let details = $state('');

	onMount(async () => {
		// Load courses
		try {
			courses = (await pb.collection('course').getFullList({
				filter: 'deleted = false',
			})) as any[];
		} catch (e: any) {
			error = e.response?.message || e.message || 'Failed to load courses';
		}
		if (!id) return;
		try {
			event = await pb.collection('exam_date').getOne(id);
			courseId = event.course ?? '';
			start = toDateInput(event.start_date ?? '');
			end = toDateInput(event.end_date ?? '');
			register = toDateInput(event.register_before ?? '');
			drop = toDateInput(event.drop_before ?? '');
			location = event.location ?? '';
			details = event.details ?? '';
		} catch (e: any) {
			error = e.response?.message || e.message || 'Failed to load exam date';
		}
	});

	async function updateExamDate(e: SubmitEvent) {
		e.preventDefault();
		pending = true;
		error = undefined;
		try {
			await pb.collection('exam_date').update(id!, {
				course: courseId || undefined,
					start_date: toIsoFromLocal(start),
					end_date: toIsoFromLocal(end),
					register_before: toIsoFromLocal(register),
					drop_before: toIsoFromLocal(drop),
				location,
				details,
			});
			await goto('/exams');
		} catch (e: any) {
			error = e.response?.message || e.message || 'Failed to update exam date';
		} finally {
			pending = false;
		}
	}

	async function softDeleteExamDate() {
		if (!confirm('Delete this exam date?')) return;
		try {
			await pb.collection('exam_date').update(id!, { deleted: true });
			await goto('/exams');
		} catch (e: any) {
			error = e.response?.message || e.message || 'Failed to delete exam date';
		}
	}
</script>

<div class="exams">
	<h1 class="exams__heading">Edit Exam Date</h1>

	{#if error}<p class="exams__form-error">{error}</p>{/if}

	{#if event}
		<form onsubmit={updateExamDate} class="exams__form">
			<div class="exams__form-group">
				<label class="exams__form-label" for="exam-course">Course</label>
				<select id="exam-course" class="exams__form-select" bind:value={courseId}>
					<option value="">Select course...</option>
					{#each courses as c}
						<option value={c.id}>{c.title || c.name}</option>
					{/each}
				</select>
			</div>
			<div class="exams__form-group">
				<label class="exams__form-label" for="exam-start">Start date</label>
				<input id="exam-start" type="date" class="exams__form-input" bind:value={start} />
			</div>
			<div class="exams__form-group">
				<label class="exams__form-label" for="exam-end">End date</label>
				<input id="exam-end" type="date" class="exams__form-input" bind:value={end} />
			</div>
			<div class="exams__form-group">
				<label class="exams__form-label" for="exam-register">Register before</label>
				<input id="exam-register" type="date" class="exams__form-input" bind:value={register} />
			</div>
			<div class="exams__form-group">
				<label class="exams__form-label" for="exam-drop">Drop before</label>
				<input id="exam-drop" type="date" class="exams__form-input" bind:value={drop} />
			</div>
			<div class="exams__form-group">
				<label class="exams__form-label" for="exam-location">Location</label>
				<input id="exam-location" type="text" class="exams__form-input" bind:value={location} />
			</div>
			<div class="exams__form-group">
				<label class="exams__form-label" for="exam-details">Details</label>
				<input id="exam-details" type="text" class="exams__form-input" bind:value={details} />
			</div>
			<div class="exams__form-actions">
				<button type="submit" class="exams__form-submit"
					>{#if pending}Saving...{:else}Save{/if}</button
				>
				<a href="/exams" onclick={(ev) => { ev.preventDefault(); goto('/exams'); }} class="exams__cancel">Cancel</a>
				<button type="button" onclick={softDeleteExamDate} class="exams__delete-btn">Delete</button>
			</div>
		</form>
	{:else}
		<p class="exams__empty">Loading exam date…</p>
	{/if}
</div>

<style>
	.exams {
		max-width: 72rem;
		margin: 0 auto;
		padding: 1.5rem;
	}

	.exams__heading {
		font-size: 1.5rem;
		font-weight: 500;
		color: var(--text-main);
		margin-bottom: 1rem;
	}

	.exams__form {
		background-color: var(--bg-panel);
		padding: 1.5rem;
		border-radius: 0.5rem;
		border: 1px solid var(--border-main);
	}

	.exams__form-group {
		margin-bottom: 1rem;
	}

	.exams__form-label {
		display: block;
		font-size: 0.875rem;
		font-weight: 500;
		color: var(--text-main);
		margin-bottom: 0.25rem;
	}

	.exams__form-input {
		width: 100%;
		padding: 0.5rem 0.75rem;
		background-color: var(--bg-input);
		border: 1px solid var(--border-main);
		border-radius: 0.375rem;
		color: var(--text-main);
		font-size: 0.875rem;
	}

	.exams__form-select {
		width: 100%;
		padding: 0.5rem 0.75rem;
		background-color: var(--bg-input);
		border: 1px solid var(--border-main);
		border-radius: 0.375rem;
		color: var(--text-main);
		font-size: 0.875rem;
		cursor: pointer;
	}

	.exams__form-actions {
		display: flex;
		gap: 0.5rem;
		margin-top: 1rem;
	}

	.exams__form-submit {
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

	.exams__form-submit:hover {
		background-color: var(--indigo-hover);
	}

	.exams__cancel {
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

	.exams__cancel:hover {
		background-color: var(--border-main);
		color: var(--text-main);
	}

	.exams__delete-btn {
		padding: 0.75rem;
		background-color: var(--bg-panel-hover);
		color: var(--red-main);
		border: none;
		border-radius: 0.375rem;
		font-size: 0.875rem;
		font-weight: 500;
		cursor: pointer;
	}

	.exams__delete-btn:hover {
		background-color: var(--red-main);
		color: white;
	}

	.exams__form-error {
		color: var(--red-main);
		font-size: 0.875rem;
		margin-top: 0.5rem;
	}

	.exams__empty {
		text-align: center;
		color: var(--text-muted);
		font-size: 0.875rem;
		margin-top: 2rem;
	}
</style>