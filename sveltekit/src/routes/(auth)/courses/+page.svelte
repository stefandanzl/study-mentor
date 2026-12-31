<script lang="ts">
	import type { RecordModel } from 'pocketbase';
	import { onMount } from 'svelte';

	import InputField from '$lib/components/InputField.svelte';
	import { seasons, statuses, types } from '$lib/const';
	import { pb } from '$lib/pocketbase';

	type Course = RecordModel & {
		name: string;
		title: string;
		curriculum?: string;
		institute: string;
		professors: string;
		code: string;
		number: string;
		type: string;
		ects: number;
		sws: number;
		difficulty_rating: number;
		status: string;
		semester_number: number;
		semester_season: string;
		url: string;
		deleted: boolean;
		source: string;
	};

	let courses = $state<Course[]>([]);
	let pending = $state(false);
	let error = $state<string | undefined>(undefined);

	let name = $state('');
	let title = $state('');
	let curriculum = $state('');
	let institute = $state('');
	let professors = $state('');
	let code = $state('');
	let number = $state('');
	let type = $state('VO');
	let ects = $state('');
	let sws = $state('');
	let difficulty = $state('');
	let status = $state('planning');
	let semester = $state('');
	let season = $state('SS');
	let url = $state('');

	async function loadCourses() {
		courses = (await pb.collection('course').getFullList({
			filter: 'deleted = false',
			expand: 'curriculum',
		})) as Course[];
	}

	async function createCourse(e: SubmitEvent) {
		e.preventDefault();
		pending = true;
		error = undefined;
		try {
			await pb.collection('course').create({
				name,
				title,
				curriculum,
				institute,
				professors,
				code,
				number,
				type,
				ects: parseFloat(ects || '0'),
				sws: parseFloat(sws || '0'),
				difficulty_rating: parseInt(difficulty || '0', 10),
				status,
				semester_number: parseInt(semester || '0', 10),
				semester_season: season,
				url,
			});
			name =
				title =
				curriculum =
				institute =
				professors =
				code =
				number =
				ects =
				sws =
				difficulty =
				semester =
				url =
					'';
			status = 'planning';
			season = 'SS';
			await loadCourses();
		} catch (e: any) {
			error = e.response?.message || e.message || 'Failed to create course';
		} finally {
			pending = false;
		}
	}

	async function deleteCourse(id: string) {
		if (!confirm('Delete this course?')) return;
		try {
			await pb.collection('course').delete(id);
			await loadCourses();
		} catch (e: any) {
			error = e.response?.message || e.message || 'Failed to delete';
		}
	}

	async function softDeleteCourse(id: string) {
		try {
			await pb.collection('course').update(id, { deleted: true, source: 'user' });
			await loadCourses();
		} catch (e: any) {
			error = e.response?.message || e.message || 'Failed to mark deleted';
		}
	}

	onMount(() => {
		loadCourses();
	});
</script>

<div class="courses">
	<h1 class="courses__heading">Courses</h1>

	<div class="courses__add">
		<form onsubmit={createCourse} class="courses__form">
			<div class="courses__form-group">
				<label class="courses__form-label" for="cr-name">Name</label>
				<input id="cr-name" type="text" class="courses__form-value" bind:value={name} />
			</div>
			<div class="courses__form-group">
				<label class="courses__form-label" for="cr-title">Title</label>
				<input id="cr-title" type="text" class="courses__form-value" bind:value={title} />
			</div>
			<div class="courses__form-group">
				<label class="courses__form-label" for="cr-curriculum">Curriculum ID</label>
				<input id="cr-curriculum" type="text" class="courses__form-value" bind:value={curriculum} />
			</div>
			<div class="courses__form-group">
				<label class="courses__form-label" for="cr-institute">Institute</label>
				<input id="cr-institute" type="text" class="courses__form-value" bind:value={institute} />
			</div>
			<div class="courses__form-group">
				<label class="courses__form-label" for="cr-professors">Professors</label>
				<input id="cr-professors" type="text" class="courses__form-value" bind:value={professors} />
			</div>
			<div class="courses__form-group">
				<label class="courses__form-label" for="cr-code">Code</label>
				<input id="cr-code" type="text" class="courses__form-value" bind:value={code} />
			</div>
			<div class="courses__form-group">
				<label class="courses__form-label" for="cr-number">Number</label>
				<input id="cr-number" type="text" class="courses__form-value" bind:value={number} />
			</div>
			<div class="courses__form-group">
				<label class="courses__form-label" for="cr-type">Type</label>
				<select id="cr-type" class="courses__form-select" bind:value={type}>
					{#each types as t}
						<option value={t}>{t}</option>
					{/each}
				</select>
			</div>
			<div class="courses__form-group">
				<label class="courses__form-label" for="cr-ects">ECTS</label>
				<input id="cr-ects" type="text" class="courses__form-value" bind:value={ects} />
			</div>
			<div class="courses__form-group">
				<label class="courses__form-label" for="cr-sws">SWS</label>
				<input id="cr-sws" type="text" class="courses__form-value" bind:value={sws} />
			</div>
			<div class="courses__form-group">
				<label class="courses__form-label" for="cr-difficulty">Difficulty (1-5)</label>
				<input id="cr-difficulty" type="text" class="courses__form-value" bind:value={difficulty} />
			</div>
			<div class="courses__form-group">
				<label class="courses__form-label" for="cr-status">Status</label>
				<select id="cr-status" class="courses__form-select" bind:value={status}>
					{#each statuses as s}
						<option value={s}>{s}</option>
					{/each}
				</select>
			</div>
			<div class="courses__form-group">
				<label class="courses__form-label" for="cr-semester">Semester Number</label>
				<input id="cr-semester" type="text" class="courses__form-value" bind:value={semester} />
			</div>
			<div class="courses__form-group">
				<label class="courses__form-label" for="cr-season">Season</label>
				<select id="cr-season" class="courses__form-select" bind:value={season}>
					{#each seasons as ss}
						<option value={ss}>{ss}</option>
					{/each}
				</select>
			</div>
			<div class="courses__form-group">
				<label class="courses__form-label" for="cr-url">URL</label>
				<input id="cr-url" type="text" class="courses__form-value" bind:value={url} />
			</div>
			<button type="submit" class="courses__form-submit"
				>{#if pending}Creating...{:else}Create Course{/if}</button
			>
			{#if error}<p class="courses__form-error">{error}</p>{/if}
		</form>
	</div>

	<div class="courses__table">
		<h2 class="courses__table-heading">All Courses</h2>
		<table class="courses__table">
			<thead>
				<tr>
					<th class="courses__table-header">Name</th>
					<th class="courses__table-header">Title</th>
					<th class="courses__table-header--right">Code</th>
					<th class="courses__table-header--right">ECTS</th>
					<th class="courses__table-header--right">Status</th>
					<th class="courses__table-header--right">Type</th>
					<th class="courses__table-header--right">Actions</th>
				</tr>
			</thead>
			<tbody>
				{#each courses as c (c.id)}
					<tr class="courses__row">
						<td class="courses__row-cell">{c.name}</td>
						<td class="courses__row-cell">{c.title}</td>
						<td class="courses__row-cell">{c.code}</td>
						<td class="courses__row-cell courses__cell--right">{c.ects}</td>
						<td class="courses__row-cell courses__cell--right courses__cell--status">{c.status}</td>
						<td class="courses__row-cell courses__cell--right">{c.type}</td>
						<td class="courses__row-cell courses__cell--actions">
							<button
								class="courses__action-btn courses__action-btn--delete"
								onclick={() => softDeleteCourse(c.id)}
							>
								Soft delete
							</button>
							<button
								class="courses__action-btn courses__action-btn--delete courses__action-btn--delete--hard"
								onclick={() => deleteCourse(c.id)}
							>
								Hard delete
							</button>
						</td>
					</tr>
				{/each}
			</tbody>
		</table>
		{#if courses.length === 0}
			<p class="courses__empty">No courses yet. Add one above.</p>
		{/if}
	</div>
</div>

<style>
	.courses {
		max-width: 72rem;
		margin: 0 auto;
		padding: 1.5rem;
	}

	.courses__heading {
		font-size: 1.75rem;
		font-weight: 600;
		color: var(--text-main);
		margin-bottom: 1.5rem;
	}

	.courses__form {
		background-color: var(--bg-panel);
		padding: 1.5rem;
		border-radius: 0.5rem;
		border: 1px solid var(--border-main);
	}

	.courses__form-group {
		margin-bottom: 1rem;
	}

	.courses__form-label {
		display: block;
		font-size: 0.875rem;
		font-weight: 500;
		color: var(--text-main);
		margin-bottom: 0.25rem;
	}

	.courses__form-value {
		width: 100%;
		padding: 0.5rem 0.75rem;
		background-color: var(--bg-input);
		border: 1px solid var(--border-main);
		border-radius: 0.375rem;
		color: var(--text-main);
		font-size: 0.875rem;
		transition: border-color 0.2s ease;
	}

	.courses__form-value:focus {
		outline: none;
		border-color: var(--indigo-main);
	}

	.courses__form-select {
		width: 100%;
		padding: 0.5rem 0.75rem;
		background-color: var(--bg-input);
		border: 1px solid var(--border-main);
		border-radius: 0.375rem;
		color: var(--text-main);
		cursor: pointer;
		font-size: 0.875rem;
	}

	.courses__form-submit {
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

	.courses__form-submit:hover {
		background-color: var(--indigo-hover);
	}

	.courses__form-error {
		color: var(--red-main);
		font-size: 0.875rem;
		margin-top: 0.5rem;
	}

	.courses__table {
		width: 100%;
		border-collapse: collapse;
		margin-top: 1.5rem;
	}

	.courses__table-heading {
		font-size: 1rem;
		font-weight: 500;
		color: var(--text-main);
		margin-bottom: 1rem;
	}

	.courses__table th {
		padding: 0.75rem 1rem;
		background-color: var(--bg-panel);
		font-size: 0.75rem;
		font-weight: 500;
		color: var(--text-muted);
		text-align: left;
	}

	.courses__table th:first-child {
		border-radius: 0.375rem 0 0 0;
	}

	.courses__table td {
		padding: 0.75rem 1rem;
		border-bottom: 1px solid var(--border-main);
	}

	.courses__row {
		background-color: var(--bg-panel);
		transition: background-color 0.2s ease;
	}

	.courses__row:hover {
		background-color: var(--bg-panel-hover);
	}

	.courses__row-cell {
		padding: 0.75rem 1rem;
		font-size: 0.875rem;
		color: var(--text-main);
	}

	.courses__row-cell--right {
		text-align: right;
	}

	.courses__cell--status {
		color: var(--green-main);
	}

	.courses__empty {
		text-align: center;
		color: var(--text-muted);
		font-size: 0.875rem;
		margin-top: 2rem;
	}

	.courses__action-btn {
		padding: 0.25rem 0.5rem;
		border: none;
		border-radius: 0.25rem;
		font-size: 0.75rem;
		font-weight: 500;
		cursor: pointer;
	}

	.courses__action-btn--delete {
		color: var(--red-main);
	}

	.courses__action-btn--delete--hard {
		margin-left: 0.5rem;
		color: var(--red-main);
	}
</style>
