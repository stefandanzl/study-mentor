<script lang="ts">
	import { onMount } from 'svelte';
	import { goto } from '$app/navigation';
	import { pb } from '$lib/pocketbase';

	let pending = $state(false);
	let error = $state<string | undefined>(undefined);

	let courses = $state<any[]>([]);
	let courseId = $state('');
	let start = $state('');
	let end = $state('');
	let register = $state('');
	let drop = $state('');
	let location = $state('');
	let details = $state('');

	onMount(async () => {
		try {
			courses = (await pb.collection('course').getFullList({
				filter: 'deleted = false',
			})) as any[];
		} catch (e: any) {
			error = e.response?.message || e.message || 'Failed to load courses';
		}
	});

	async function createExamDate(e: SubmitEvent) {
		e.preventDefault();
		pending = true;
		error = undefined;
		try {
			await pb.collection('exam_date').create({
				course: courseId,
				start_date: start,
				end_date: end,
				register_before: register || undefined,
				drop_before: drop || undefined,
				location,
				details,
			});
			await goto('/exams');
		} catch (e: any) {
			error = e.response?.message || e.message || 'Failed to create exam date';
		} finally {
			pending = false;
		}
	}
</script>

<div class="exams">
	<h1 class="exams__heading">Add Exam Date</h1>

	{#if error}<p class="exams__form-error">{error}</p>{/if}

	<form onsubmit={createExamDate} class="exams__form">
		<div class="exams__form-group">
			<label class="exams__form-label" for="new-exam-course">Course</label>
			<select id="new-exam-course" class="exams__form-select" bind:value={courseId}>
				<option value="">Select course...</option>
				{#each courses as c}
					<option value={c.id}>{c.title || c.name}</option>
				{/each}
			</select>
		</div>
		<div class="exams__form-group">
			<label class="exams__form-label" for="new-exam-start">Start date</label>
			<input id="new-exam-start" type="date" class="exams__form-input" bind:value={start} />
		</div>
		<div class="exams__form-group">
			<label class="exams__form-label" for="new-exam-end">End date</label>
			<input id="new-exam-end" type="date" class="exams__form-input" bind:value={end} />
		</div>
		<div class="exams__form-group">
			<label class="exams__form-label" for="new-exam-register">Register before</label>
			<input id="new-exam-register" type="date" class="exams__form-input" bind:value={register} />
		</div>
		<div class="exams__form-group">
			<label class="exams__form-label">Drop before</label>
			<input type="date" class="exams__form-input" bind:value={drop} />
		</div>
		<div class="exams__form-group">
			<label class="exams__form-label">Location</label>
			<input type="text" class="exams__form-input" bind:value={location} />
		</div>
		<div class="exams__form-group">
			<label class="exams__form-label">Details</label>
			<input type="text" class="exams__form-input" bind:value={details} />
		</div>
		<button type="submit" class="exams__form-submit"
			>{#if pending}Creating...{:else}Create Exam Date{/if}</button
		>
	</form>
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

	.exams__form-submit {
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

	.exams__form-submit:hover {
		background-color: var(--indigo-hover);
	}

	.exams__form-error {
		color: var(--red-main);
		font-size: 0.875rem;
		margin-top: 0.5rem;
	}
</style>