<script lang="ts">
	import { onMount } from 'svelte';
	import { goto } from '$app/navigation';
	import { pb } from '$lib/pocketbase';
	import { formatDateTime } from '$lib/utils';

	let exams = $state<any[]>([]);
	let loading = $state(false);
	let error = $state<string | undefined>(undefined);

	onMount(() => loadExams());

	async function loadExams() {
		if (loading) return;
		loading = true;
		error = undefined;
		try {
			exams = (await pb.collection('exam_date').getFullList({
				filter: 'deleted = false',
				expand: 'course',
				sort: '-start_date',
			})) as any[];
		} catch (e: any) {
			error = e.response?.message || e.message || 'Failed to load exam dates';
		} finally {
			loading = false;
		}
	}

	async function softDelete(id: string) {
		if (!confirm('Delete this exam date?')) return;
		try {
			await pb.collection('exam_date').update(id, { deleted: true });
			await loadExams();
		} catch (e: any) {
			error = e.response?.message || e.message || 'Failed to delete exam date';
		}
	}
</script>

<div class="exams">
	<h1 class="exams__heading">Exam Dates</h1>

	<div class="exams__actions">
		<a href="/exams/new" onclick={(e) => { e.preventDefault(); goto('/exams/new'); }} class="exams__add-btn">Add Exam Date</a>
	</div>

	<table class="exams__table">
		<thead>
			<tr>
				<th>Course</th>
				<th>Start</th>
				<th>End</th>
				<th>Register before</th>
				<th>Drop before</th>
				<th>Location</th>
				<th>Details</th>
				<th>Actions</th>
			</tr>
		</thead>
		<tbody>
			{#each exams as e (e.id)}
				<tr>
					<td>{e.expand?.course?.title || e.course || '-'}</td>
					<td>{formatDateTime(e.start_date)}</td>
					<td>{formatDateTime(e.end_date)}</td>
					<td>{formatDateTime(e.register_before) || '-'}</td>
					<td>{formatDateTime(e.drop_before) || '-'}</td>
					<td>{e.location}</td>
					<td>{e.details}</td>
					<td>
						<a href={`/exams/${e.id}`} onclick={(ev) => { ev.preventDefault(); goto(`/exams/${e.id}`); }} class="exams__edit">Edit</a>
						<button onclick={() => softDelete(e.id)} class="exams__delete">Delete</button>
					</td>
				</tr>
			{/each}
		</tbody>
	</table>

	{#if exams.length === 0}
		<p class="exams__empty">No exam dates yet. Add one above.</p>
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

	.exams__actions {
		display: flex;
		justify-content: flex-end;
		margin-bottom: 1rem;
	}

	.exams__add-btn {
		padding: 0.5rem 1rem;
		background-color: var(--indigo-main);
		color: white;
		border: none;
		border-radius: 0.375rem;
		font-size: 0.875rem;
		font-weight: 500;
		cursor: pointer;
		text-decoration: none;
	}

	.exams__add-btn:hover {
		background-color: var(--indigo-hover);
	}

	.exams__table {
		width: 100%;
		border-collapse: collapse;
		font-size: 0.875rem;
		background-color: var(--bg-panel);
		border: 1px solid var(--border-main);
		border-radius: 0.5rem;
		overflow: hidden;
	}

	.exams__table th {
		padding: 0.75rem 1rem;
		text-align: left;
		background-color: var(--bg-panel-hover);
		color: var(--text-muted);
		font-size: 0.75rem;
		font-weight: 600;
		text-transform: uppercase;
	}

	.exams__table td {
		padding: 0.75rem 1rem;
		border-bottom: 1px solid var(--border-main);
		color: var(--text-main);
	}

	.exams__table tr:last-child td {
		border-bottom: none;
	}

	.exams__edit {
		color: var(--indigo-main);
		text-decoration: none;
		margin-right: 0.5rem;
	}

	.exams__delete {
		color: var(--red-main);
		background: none;
		border: none;
		cursor: pointer;
		font-size: 0.875rem;
	}

	.exams__empty {
		text-align: center;
		color: var(--text-muted);
		font-size: 0.875rem;
		margin-top: 2rem;
	}
</style>