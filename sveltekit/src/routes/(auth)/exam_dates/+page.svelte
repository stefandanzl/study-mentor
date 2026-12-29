<script lang="ts">
	import type { RecordModel } from 'pocketbase';
	import { onMount } from 'svelte';

	import { goto } from '$app/navigation';
	import InputField from '$lib/components/InputField.svelte';
	import SubmitButton from '$lib/components/SubmitButton.svelte';
	import { pb } from '$lib/pocketbase';
	import { formatDateTime } from '$lib/utils';

	type Course = RecordModel & {
		title: string;
	};

	type ExamDate = RecordModel & {
		course: Course;
		start_date: string;
		end_date: string;
		register_before?: string;
		drop_before?: string;
		location: string;
		details: string;
		deleted: boolean;
		source: string;
	};

	let examDates = $state<any[]>([]);
	let pending = $state(false);
	let error = $state<string | undefined>(undefined);

	let courseId = $state('');
	let start = $state('');
	let end = $state('');
	let register = $state('');
	let drop = $state('');
	let location = $state('');
	let details = $state('');

	const typeOptions = ['VO', 'UE', 'VU', 'KU', 'LU', 'PR'];

	onMount(async () => {
		try {
			examDates = (await pb.collection('exam_date').getFullList({
				filter: 'deleted = false',
				expand: 'course',
			})) as ExamDate[];
		} catch (e) {
			console.error('Failed to load exam dates:', e);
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
			courseId = start = end = register = drop = location = details = '';
			pending = false;
			await pb.collection('exam_date').getList(1, 100, {
				filter: 'deleted = false',
				expand: 'course',
			});
		} catch (e: any) {
			error = e.response?.message || e.message || 'Failed to create exam date';
		} finally {
			pending = false;
		}
	}

	async function softDelete(id: string) {
		try {
			await pb.collection('exam_date').update(id, { deleted: true, source: 'user' });
			examDates = (await pb.collection('exam_date').getFullList({
				filter: 'deleted = false',
				expand: 'course',
			})) as ExamDate[];
		} catch (e: any) {
			error = e.response?.message || e.message || 'Failed to mark deleted';
		}
	}
</script>

<div class="exam-dates">
	<h1 class="exam-dates__heading">Exam Dates</h1>

	<div class="exam-dates__add">
		<form onsubmit={createExamDate} class="exam-dates__form">
			<div class="exam-dates__form-group">
				<label for="course" class="exam-dates__form-label">Course</label>
				<select id="course" class="exam-dates__form-select" bind:value={courseId}>
					<option value="">Select course...</option>
					{#each examDates as ed}
						<option value={ed.expand?.course?.id || ed.course}>{ed.expand?.course?.title || ed.course}</option>
					{/each}
				</select>
			</div>
			<div class="exam-dates__form-group">
				<!-- svelte-ignore a11y_label_has_associated_control -->
				<label for="start_date" class="exam-dates__form-label">Start date</label>
				<input id="start_date" type="date" class="exam-dates__form-input" bind:value={start} />
			</div>
			<div class="exam-dates__form-group">
				<label for="end_date" class="exam-dates__form-label">End date</label>
				<input id="end_date" type="date" class="exam-dates__form-input" bind:value={end} />
			</div>
			<div class="exam-dates__form-group">
				<label for="reg_before" class="exam-dates__form-label">Register before</label>
				<input id="reg_before" type="date" class="exam-dates__form-input" bind:value={register} />
			</div>
			<div class="exam-dates__form-group">
				<label for="drp_before" class="exam-dates__form-label">Drop before</label>
				<input id="drp_before" type="date" class="exam-dates__form-input" bind:value={drop} />
			</div>
			<div class="exam-dates__form-group">
				<label for="loc" class="exam-dates__form-label">Location</label>
				<input id="loc" type="text" class="exam-dates__form-input" bind:value={location} />
			</div>
			<div class="exam-dates__form-group">
				<label for="det" class="exam-dates__form-label">Details</label>
				<input id="det" type="text" class="exam-dates__form-input" bind:value={details} />
			</div>
			<button type="submit" class="exam-dates__form-submit"
				>{#if pending}Creating...{:else}Create Exam Date{/if}</button
			>
			{#if error}<p class="exam-dates__form-error">{error}</p>{/if}
		</form>
	</div>

	<div class="exam-dates__table">
		<h2 class="exam-dates__table-heading">All Exam Dates</h2>
		<table class="exam-dates__table">
			<thead>
				<tr class="exam-dates__row">
					<th class="exam-dates__cell">Course</th>
					<th class="exam-dates__cell">Start</th>
					<th class="exam-dates__cell--right">End</th>
					<th class="exam-dates__cell--right">Register</th>
					<th class="exam-dates__cell--right">Drop</th>
					<th class="exam-dates__cell">Location</th>
					<th class="exam-dates__cell">Details</th>
					<th class="exam-dates__cell--actions">Actions</th>
				</tr>
			</thead>
			<tbody>
				{#each examDates as ed (ed.id)}
					<tr class="exam-dates__row">
						<td class="exam-dates__cell courses__row-cell">
							{ed.expand?.course?.title || ed.course || '-'}
						</td>
						<td class="exam-dates__cell courses__row-cell courses__row-cell--right"
							>{formatDateTime(ed.start_date)}</td
						>
						<td class="exam-dates__cell courses__row-cell courses__row-cell--right"
							>{formatDateTime(ed.end_date)}</td
						>
						<td class="exam-dates__cell courses__row-cell courses__row-cell--right"
							>{formatDateTime(ed.register_before) || '-'}</td
						>
						<td class="exam-dates__cell courses__row-cell courses__row-cell--right"
							>{formatDateTime(ed.drop_before) || '-'}</td
						>
						<td class="exam-dates__cell courses__row-cell courses__row-cell--right"
							>{ed.location}</td
						>
						<td class="exam-dates__cell courses__row-cell courses__row-cell--right">{ed.details}</td
						>
						<td class="exam-dates__cell courses__row-cell courses__row-cell--actions">
							<button
								class="exam-dates__action-btn exam-dates__action-btn--delete"
								onclick={() => softDelete(ed.id)}
							>
								Soft delete
							</button>
						</td>
					</tr>
				{/each}
			</tbody>
		</table>
		{#if examDates.length === 0}
			<p class="exam-dates__empty">No exam dates yet. Add one above.</p>
		{/if}
	</div>
</div>

<style>
	.exam-dates {
		max-width: 72rem;
		margin: 0 auto;
		padding: 1.5rem;
	}

	.exam-dates__heading {
		font-size: 1.5rem;
		font-weight: 500;
		color: var(--text-main);
		margin-bottom: 1rem;
	}

	.exam-dates__form {
		background-color: var(--bg-panel);
		padding: 1.5rem;
		border-radius: 0.5rem;
		border: 1px solid var(--border-main);
	}

	.exam-dates__form-group {
		margin-bottom: 1rem;
	}

	.exam-dates__form-label {
		display: block;
		font-size: 0.875rem;
		font-weight: 500;
		color: var(--text-main);
		margin-bottom: 0.25rem;
	}

	.exam-dates__form-input {
		width: 100%;
		padding: 0.5rem 0.75rem;
		background-color: var(--bg-input);
		border: 1px solid var(--border-main);
		border-radius: 0.375rem;
		color: var(--text-main);
		font-size: 0.875rem;
		transition: border-color 0.2s ease;
	}

	.exam-dates__form-select {
		width: 100%;
		padding: 0.5rem 0.75rem;
		background-color: var(--bg-input);
		border: 1px solid var(--border-main);
		border-radius: 0.375rem;
		color: var(--text-main);
		font-size: 0.875rem;
		cursor: pointer;
		transition: border-color 0.2s ease;
	}

	.exam-dates__form-select:focus {
		outline: none;
		border-color: var(--indigo-main);
	}

	.exam-dates__form-submit {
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

	.exam-dates__form-submit:hover {
		background-color: var(--indigo-hover);
	}

	.exam-dates__form-error {
		color: var(--red-main);
		font-size: 0.875rem;
		margin-top: 0.5rem;
	}

	.exam-dates__table {
		width: 100%;
		border-collapse: collapse;
		margin-top: 1.5rem;
	}

	.exam-dates__row {
		background-color: var(--bg-panel);
		transition: background-color 0.2s ease;
	}

	.exam-dates__row:hover {
		background-color: var(--bg-panel-hover);
	}

	.exam-dates__cell {
		padding: 0.5rem 0.75rem;
		font-size: 0.875rem;
		color: var(--text-main);
	}

	.exam-dates__cell--right {
		text-align: right;
	}

	.exam-dates__cell--actions {
		display: flex;
		justify-content: flex-end;
		white-space: nowrap;
	}

	.exam-dates__empty {
		text-align: center;
		color: var(--text-muted);
		font-size: 0.875rem;
		margin-top: 2rem;
	}
</style>
