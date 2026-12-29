<script lang="ts">
	import { onMount } from 'svelte';

	import { goto } from '$app/navigation';
	import { pb } from '$lib/pocketbase';
	import { formatDateTime } from '$lib/utils';

	let preparations = $state<any[]>([]);
	let pending = $state(false);
	let error = $state<string | undefined>(undefined);
	let result = $state<any>(null);

	let courseId = $state('');
	let examDate = $state('');
	let safetyFactor = $state('1.2');
	let hoursPerDay = $state('4');
	let daysPerWeek = $state('5');
	let status = $state('geplant');

	onMount(async () => {
		try {
			const data = await pb.collection('preparation').getFullList({
				filter: 'deleted = false',
				expand: 'course',
			});
			preparations = data;
		} catch (e) {
			console.error('Failed to load preparations:', e);
		}
	});

	async function createPreparation(e: SubmitEvent) {
		e.preventDefault();
		pending = true;
		error = undefined;
		result = null;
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
			status = 'geplant';
			await pb.collection('preparation').getList(1, 100, {
				filter: 'deleted = false',
				expand: 'course',
			});
		} catch (e: any) {
			error = e.response?.message || e.message || 'Failed to create preparation';
		} finally {
			pending = false;
		}
	}

	async function calcWorkload(id: string, ects: number, safety: number) {
		try {
			const res = await pb.send('/api/study/workload', {
				method: 'POST',
				body: JSON.stringify({ preparation: id, ects, safety_factor: safety }),
				headers: { 'Content-Type': 'application/json' },
			});
			result = res;
		} catch (e: any) {
			error = e.response?.message || e.message || 'Workload calculation failed';
		}
	}

	async function backwardPlan(
		id: string,
		examDate: string,
		ects: number,
		safety: number,
		hoursPerDay: number,
		daysPerWeek: number,
	) {
		try {
			const res = await pb.send('/api/study/plan', {
				method: 'POST',
				body: JSON.stringify({
					preparation: id,
					exam_date: examDate,
					ects,
					safety_factor: safety,
					hours_per_day: hoursPerDay,
					days_per_week: daysPerWeek,
				}),
			});
			result = res;
		} catch (e: any) {
			error = e.response?.message || e.message || 'Backward planning failed';
		}
	}

	async function softDelete(id: string) {
		try {
			await pb.collection('preparation').update(id, { deleted: true, source: 'user' });
			await pb.collection('preparation').getList(1, 100, {
				filter: 'deleted = false',
				expand: 'course',
			});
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
				<label class="preparations__form-label">Course</label>
				<select class="preparations__form-select">
					<option value="">Select course...</option>
					{#each preparations as p}
						<option value={p.expand?.course?.id || p.course}>{p.expand?.course?.title || p.expand?.course?.name || p.course || '—'}</option>
					{/each}
				</select>
			</div>
			<div class="preparations__form-group">
				<label class="preparations__form-label">Exam date</label>
				<input type="date" class="preparations__form-input" bind:value={examDate} />
			</div>
			<div class="preparations__form-group">
				<label class="preparations__form-label">Safety factor</label>
				<input type="text" class="preparations__form-input" bind:value={safetyFactor} />
			</div>
			<div class="preparations__form-group">
				<label class="preparations__form-label">Hours/day</label>
				<input type="text" class="preparations__form-input" bind:value={hoursPerDay} />
			</div>
			<div class="preparations__form-group">
				<label class="preparations__form-label">Days/week</label>
				<input type="text" class="preparations__form-input" bind:value={daysPerWeek} />
			</div>
			<div class="preparations__form-group">
				<label class="preparations__form-label">Status</label>
				<select class="preparations__form-select">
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
		<form
			onsubmit={(e) => {
				e.preventDefault();
				const formData = new FormData(e.currentTarget as HTMLFormElement);
				const id = formData.get('calcId') as string;
				const ects = parseFloat(formData.get('calcEcts') as string) || 0;
				const safety = parseFloat(formData.get('calcSafety') as string) || 1.2;
				calcWorkload(id, ects, safety);
			}}
			class="preparations__workload-form"
		>
			<div class="preparations__workload-input">
				<label class="preparations__workload-label">Preparation ID</label>
				<input type="text" class="preparations__workload-input-field" name="calcId" />
			</div>
			<div class="preparations__workload-input">
				<label class="preparations__workload-label">ECTS</label>
				<input type="text" class="preparations__workload-input-field" name="calcEcts" />
			</div>
			<div class="preparations__workload-input">
				<label class="preparations__workload-label">Safety factor</label>
				<input type="text" class="preparations__workload-input-field" name="calcSafety" />
			</div>
			<button type="submit" class="preparations__workload-submit"
				>{#if pending}Calculating...{:else}Calculate{/if}</button
			>
		</form>
	</div>

	{#if result}
		<div class="preparations__result">
			<h3 class="preparations__result-heading">Result</h3>
			<pre class="preparations__result-body">{JSON.stringify(result, null, 2)}</pre>
		</div>
	{/if}

	{#if error}<p class="preparations__form-error">{error}</p>{/if}

	<div class="preparations__table">
		<h2 class="preparations__table-heading">All Preparations</h2>
		<table class="preparations__table">
			<thead>
				<tr class="preparations__row">
					<th class="preparations__cell">Course</th>
					<th class="preparations__cell">Exam date</th>
					<th class="preparations__cell--right">Safety</th>
					<th class="preparations__cell--right">Total hours</th>
					<th class="preparations__cell--right">Study weeks</th>
					<th class="preparations__cell">Start</th>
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
						<td class="preparations__cell--right">{p.total_hours}</td>
						<td class="preparations__cell--right">{p.study_weeks}</td>
						<td class="preparations__cell">{formatDateTime(p.study_start) || '-'}</td>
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
		cursor: pointer;
		font-size: 0.875rem;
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

	.preparations__workload-form {
		display: grid;
		grid-template-columns: repeat(auto-fit, minmax(150px, 1fr));
		gap: 0.75rem;
		margin-bottom: 1rem;
	}

	.preparations__workload-input {
		display: flex;
		flex-direction: column;
	}

	.preparations__workload-label {
		font-size: 0.75rem;
		font-weight: 500;
		color: var(--text-main);
		margin-bottom: 0.25rem;
	}

	.preparations__workload-input-field {
		width: 100%;
		padding: 0.5rem 0.75rem;
		background-color: var(--bg-input);
		border: 1px solid var(--border-main);
		border-radius: 0.375rem;
		color: var(--text-main);
		font-size: 0.875rem;
	}

	.preparations__workload-submit {
		width: 100%;
		padding: 0.75rem;
		background-color: var(--green-main);
		color: white;
		border: none;
		border-radius: 0.375rem;
		font-size: 0.875rem;
		font-weight: 500;
		cursor: pointer;
	}

	.preparations__workload-submit:hover {
		background-color: var(--green-hover);
	}

	.preparations__result {
		margin-top: 1rem;
		padding: 1rem;
		background-color: var(--bg-panel);
		border: 1px solid var(--green-main);
		border-radius: 0.375rem;
	}

	.preparations__result-heading {
		font-size: 0.875rem;
		font-weight: 500;
		color: var(--green-main);
		margin-bottom: 0.5rem;
	}

	.preparations__result-body {
		font-size: 0.875rem;
		color: var(--text-main);
		white-space: pre-wrap;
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
	}

	.preparations__cell--right {
		text-align: right;
	}

	.preparations__cell--actions {
		display: flex;
		justify-content: flex-end;
		white-space: nowrap;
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
