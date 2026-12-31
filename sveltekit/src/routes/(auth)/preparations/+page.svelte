<script lang="ts">
	import { onMount } from 'svelte';

	import { goto } from '$app/navigation';
	import { pb } from '$lib/pocketbase';
	import { formatDateTime } from '$lib/utils';

	let preparations = $state<any[]>([]);
	let courses = $state<any[]>([]);
	let pending = $state(false);
	let error = $state<string | undefined>(undefined);

	let courseId = $state('');
	let examDate = $state('');
	let safetyFactor = $state('1.2');
	let hoursPerDay = $state('4');
	let daysPerWeek = $state('5');
	let status = $state('geplan');

	onMount(async () => {
		try {
			courses = (await pb.collection('course').getFullList({
				filter: 'deleted = false',
			})) as any[];
			const data = await pb.collection('preparation').getFullList({
				filter: 'deleted = false',
				expand: 'course',
			});
			preparations = data;
		} catch (e) {
			console.error('Failed to load data:', e);
		}
	});

	async function createPreparation(e: SubmitEvent) {
		e.preventDefault();
		pending = true;
		error = undefined;
		try {
			await pb.collection('preparation').create({
				course: courseId,
				exam_date: examDate || undefined,
				safety_factor: parseFloat(safetyFactor || '1.2'),
				total_hours: 0,
				study_weeks: 0,
				hours_per_day: parseInt(hoursPerDay || '4', 10),
				days_per_week: parseInt(daysPerWeek || '5', 10),
				status,
			});
			courseId = examDate = '';
			safetyFactor = '1.2';
			hoursPerDay = '4';
			daysPerWeek = '5';
			status = 'geplan';
			const data = await pb.collection('preparation').getFullList({
				filter: 'deleted = false',
				expand: 'course',
			});
			preparations = data;
		} catch (e: any) {
			error = e.response?.message || e.message || 'Failed to create preparation';
		} finally {
			pending = false;
		}
	}

	async function softDelete(id: string) {
		if (!confirm('Delete this preparation?')) return;
		try {
			await pb.collection('preparation').update(id, { deleted: true, source: 'user' });
			const data = await pb.collection('preparation').getFullList({
				filter: 'deleted = false',
				expand: 'course',
			});
			preparations = data;
		} catch (e: any) {
			error = e.response?.message || e.message || 'Failed to mark deleted';
		}
	}
</script>

<div class="preparations">
	<h1 class="preparations__heading">Exam Preparation &amp; Workload</h1>

	<div class="preparations__add">
		<form onsubmit={createPreparation} class="preparations__form">
			<div class="preparations__form-group">
				<label class="preparations__form-label" for="prep-course">Course</label>
				<select id="prep-course" class="preparations__form-select" bind:value={courseId}>
					<option value="">Select course...</option>
					{#each courses as c}
						<option value={c.id}>{c.title || c.name || c.id}</option>
					{/each}
				</select>
			</div>
			<div class="preparations__form-group">
				<label class="preparations__form-label" for="prep-exam-date">Exam date</label>
				<input id="prep-exam-date" type="date" class="preparations__form-input" bind:value={examDate} />
			</div>
			<div class="preparations__form-group">
				<label class="preparations__form-label" for="prep-safety">Safety factor</label>
				<input id="prep-safety" type="text" class="preparations__form-input" bind:value={safetyFactor} />
			</div>
			<div class="preparations__form-group">
				<label class="preparations__form-label" for="prep-hours-day">Hours/day</label>
				<input id="prep-hours-day" type="text" class="preparations__form-input" bind:value={hoursPerDay} />
			</div>
			<div class="preparations__form-group">
				<label class="preparations__form-label" for="prep-days-week">Days/week</label>
				<input id="prep-days-week" type="text" class="preparations__form-input" bind:value={daysPerWeek} />
			</div>
			<div class="preparations__form-group">
				<label class="preparations__form-label" for="prep-status">Status</label>
				<select id="prep-status" class="preparations__form-select" bind:value={status}>
					<option value="geplant">Geplant</option>
					<option value="laufend">Laufend</option>
					<option value="bestanden">Bestanden</option>
					<option value="abgebrochen">Abgebrochen</option>
				</select>
			</div>
			<button type="submit" class="preparations__form-submit"
				>{#if pending}Creating...{:else}Create Preparation{/if}</button
			>
			{#if error}<p class="preparations__form-error">{error}</p>{/if}
		</form>
	</div>

	<div class="preparations__workload">
		<h2 class="preparations__table-heading">Workload Calculation</h2>
		<p class="preparations__formula">
			Formula: total_hours = ECTS × 25 (hours per ECTS) × safety_factor
		</p>
	</div>

	{#if error}<p class="preparations__form-error">{error}</p>{/if}

	<div class="preparations__table">
		<h2 class="preparations__table-heading">All Preparations</h2>
		<table class="preparations__table">
			<thead>
				<tr class="preparations__row">
					<th class="preparations__cell">Course</th>
					<th class="preparations__cell">Exam date</th>
					<th class="preparations__cell--right">Safety</th>
					<th class="preparations__cell--right">Hours/day</th>
					<th class="preparations__cell--right">Days/week</th>
					<th class="preparations__cell">Status</th>
					<th class="preparations__cell--actions">Actions</th>
				</tr>
			</thead>
			<tbody>
				{#each preparations as p}
					<tr class="preparations__row">
						<td class="preparations__cell">{p.expand?.course?.title || p.course || '-'}</td>
						<td class="preparations__cell">{formatDateTime(p.exam_date)}</td>
						<td class="preparations__cell--right">{p.safety_factor}</td>
						<td class="preparations__cell--right">{p.hours_per_day}</td>
						<td class="preparations__cell--right">{p.days_per_week}</td>
						<td class="preparations__cell">{p.status}</td>
						<td class="preparations__cell preparations__cell--actions">
							<button
								class="preparations__action-btn preparations__action-btn--delete"
								onclick={() => softDelete(p.id)}
							>
								Soft delete
							</button>
						</td>
					</tr>
				{/each}
			</tbody>
		</table>
		{#if preparations.length === 0}
			<p class="preparations__empty">No preparations yet. Add one above.</p>
		{/if}
	</div>
</div>

<style>
	.preparations {
		max-width: 72rem;
		margin: 0 auto;
		padding: 1.5rem;
	}

	.preparations__heading {
		font-size: 1.5rem;
		font-weight: 500;
		color: var(--text-main);
		margin-bottom: 1rem;
	}

	.preparations__form {
		background-color: var(--bg-panel);
		padding: 1.5rem;
		border-radius: 0.5rem;
		border: 1px solid var(--border-main);
	}

	.preparations__form-group {
		margin-bottom: 1rem;
	}

	.preparations__form-label {
		display: block;
		font-size: 0.875rem;
		font-weight: 500;
		color: var(--text-main);
		margin-bottom: 0.25rem;
	}

	.preparations__form-input {
		width: 100%;
		padding: 0.5rem 0.75rem;
		background-color: var(--bg-input);
		border: 1px solid var(--border-main);
		border-radius: 0.375rem;
		color: var(--text-main);
		font-size: 0.875rem;
		transition: border-color 0.2s ease;
	}

	.preparations__form-input:focus {
		outline: none;
		border-color: var(--indigo-main);
	}

	.preparations__form-select {
		width: 100%;
		padding: 0.5rem 0.75rem;
		background-color: var(--bg-input);
		border: 1px solid var(--border-main);
		border-radius: 0.375rem;
		color: var(--text-main);
		font-size: 0.875rem;
		cursor: pointer;
	}

	.preparations__form-select:focus {
		outline: none;
		border-color: var(--indigo-main);
	}

	.preparations__form-submit {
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

	.preparations__form-submit:hover {
		background-color: var(--indigo-hover);
	}

	.preparations__form-error {
		color: var(--red-main);
		font-size: 0.875rem;
		margin-top: 0.5rem;
	}

	.preparations__workload {
		margin-top: 1.5rem;
		background-color: var(--bg-panel);
		padding: 1.5rem;
		border-radius: 0.5rem;
		border: 1px solid var(--border-main);
	}

	.preparations__table-heading {
		font-size: 1rem;
		font-weight: 500;
		color: var(--text-main);
		margin-bottom: 0.5rem;
	}

	.preparations__formula {
		font-size: 0.875rem;
		color: var(--text-muted);
		margin-bottom: 1rem;
	}

	.preparations__table {
		width: 100%;
		border-collapse: collapse;
		margin-top: 1.5rem;
	}

	.preparations__row {
		background-color: var(--bg-panel);
		transition: background-color 0.2s ease;
	}

	.preparations__row:hover {
		background-color: var(--bg-panel-hover);
	}

	.preparations__cell {
		padding: 0.5rem 0.75rem;
		font-size: 0.875rem;
		color: var(--text-main);
		border-bottom: 1px solid var(--border-main);
	}

	.preparations__cell--right {
		text-align: right;
	}

	.preparations__cell--actions {
		display: flex;
		justify-content: flex-end;
		white-space: nowrap;
	}

	.preparations__table tr:last-child .preparations__cell {
		border-bottom: none;
	}

	.preparations__empty {
		text-align: center;
		color: var(--text-muted);
		font-size: 0.875rem;
		margin-top: 2rem;
	}

	.preparations__action-btn {
		padding: 0.25rem 0.5rem;
		border: none;
		border-radius: 0.25rem;
		font-size: 0.75rem;
		font-weight: 500;
		cursor: pointer;
		color: var(--red-main);
	}
</style>