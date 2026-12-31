<script lang="ts">
	import type { RecordModel } from 'pocketbase';
	import { onMount } from 'svelte';

	import { goto } from '$app/navigation';
	import { pb } from '$lib/pocketbase';
	import { formatDateTime } from '$lib/utils';

	type Chapter = RecordModel & {
		title: string;
		number: string;
		course?: string;
	};

	type Session = RecordModel & {
		chapter?: string;
		start_date: string;
		end_date: string;
		hours: number;
		note: string;
		rating: number;
		work_type: string;
		deleted: boolean;
		source: string;
	};

	let sessions = $state<Session[]>([]);
	let chapters = $state<Chapter[]>([]);
	let loading = $state(false);
	let error = $state<string | undefined>(undefined);

	const workTypes = [
		'reading_script',
		'past_papers',
		'reading_summary',
		'writing_summary',
		'chatting_llm',
		'exercise_calc',
		'reading_book',
		'flashcards',
		'teaching',
	];

	onMount(async () => {
		await loadChapters();
		await loadSessions();
	});

	async function loadChapters() {
		try {
			chapters = (await pb.collection('chapter').getFullList({
				filter: 'deleted = false',
				sort: 'course,index',
			})) as Chapter[];
		} catch (e: any) {
			console.error('Failed to load chapters:', e.response?.message || e.message);
		}
	}

	async function loadSessions() {
		loading = true;
		error = undefined;
		try {
			sessions = (await pb.collection('session').getFullList({
				filter: 'deleted = false',
				expand: 'chapter',
				sort: '-start_date',
			})) as Session[];
		} catch (e: any) {
			error = e.response?.message || e.message || 'Failed to load sessions';
		} finally {
			loading = false;
		}
	}

	function chapterLabel(ch: Chapter | undefined) {
		if (!ch) return '-';
		return `${ch.number} — ${ch.title}`;
	}
</script>

<div class="sessions">
	<h1 class="sessions__heading">Sessions</h1>

	<div class="sessions__actions">
		<button class="sessions__action sessions__action--log" onclick={() => goto('/sessions/log')}>
			Log session
		</button>
		<button class="sessions__action sessions__action--plan" onclick={() => goto('/sessions/plan')}>
			Plan session
		</button>
	</div>

	{#if error}<p class="sessions__error">{error}</p>{/if}

	<div class="sessions__table">
		<h2 class="sessions__table-heading">All Sessions</h2>
		<table class="sessions__table">
			<thead>
				<tr class="sessions__row">
					<th class="sessions__cell">Chapter</th>
					<th class="sessions__cell">Start</th>
					<th class="sessions__cell--right">End</th>
					<th class="sessions__cell--right">Hours</th>
					<th class="sessions__cell--right">Rating</th>
					<th class="sessions__cell">Work type</th>
					<th class="sessions__cell">Note</th>
					<th class="sessions__cell--actions">Actions</th>
				</tr>
			</thead>
			<tbody>
				{#each sessions as s (s.id)}
					<tr class="sessions__row">
						<td class="sessions__cell">
							{s.expand?.chapter?.number || s.chapter || '-'}
						</td>
						<td class="sessions__cell sessions__cell--right">{formatDateTime(s.start_date)}</td>
						<td class="sessions__cell sessions__cell--right">{formatDateTime(s.end_date)}</td>
						<td class="sessions__cell sessions__cell--right">{s.hours}</td>
						<td class="sessions__cell sessions__cell--right">{s.rating}</td>
						<td class="sessions__cell">{s.work_type.replace(/_/g, ' ')}</td>
						<td class="sessions__cell">{s.note}</td>
						<td class="sessions__cell sessions__cell--actions">
							{#if !s.deleted}
								<button
									class="sessions__action-btn sessions__action-btn--edit"
									onclick={(ev) => {
										ev.stopPropagation();
										goto(`/sessions/edit/${s.id}`);
									}}
								>
									Edit
								</button>
								<button
									class="sessions__action-btn sessions__action-btn--delete"
									onclick={(ev) => {
										ev.stopPropagation();
										goto(`/sessions/delete/${s.id}`);
									}}
								>
									Delete
								</button>
							{:else}
								<span class="sessions__empty">—</span>
							{/if}
						</td>
					</tr>
				{/each}
			</tbody>
		</table>
		{#if sessions.length === 0}
			<p class="sessions__empty">No sessions yet. Log your first session above.</p>
		{/if}
	</div>
</div>

<style>
	.sessions {
		max-width: 72rem;
		margin: 0 auto;
		padding: 1.5rem;
	}

	.sessions__heading {
		font-size: 1.75rem;
		font-weight: 600;
		color: var(--text-main);
		margin-bottom: 0.5rem;
	}

	.sessions__actions {
		display: flex;
		gap: 0.75rem;
		margin-bottom: 1.5rem;
		flex-wrap: wrap;
	}

	.sessions__action {
		padding: 0.75rem 1.5rem;
		border-radius: 0.375rem;
		border: none;
		font-size: 0.875rem;
		font-weight: 500;
		cursor: pointer;
		color: white;
	}

	.sessions__action--log {
		background-color: var(--indigo-main);
	}

	.sessions__action--log:hover {
		background-color: var(--indigo-hover);
	}

	.sessions__action--plan {
		background-color: var(--green-main);
	}

	.sessions__action--plan:hover {
		background-color: var(--green-hover);
	}

	.sessions__error {
		color: var(--red-main);
		font-size: 0.875rem;
		margin-bottom: 1rem;
	}

	.sessions__table {
		width: 100%;
		border-collapse: collapse;
		margin-top: 1.5rem;
	}

	.sessions__table-heading {
		font-size: 1rem;
		font-weight: 500;
		color: var(--text-main);
		margin-bottom: 0.5rem;
	}

	.sessions__row {
		background-color: var(--bg-panel);
		transition: background-color 0.2s ease;
		cursor: pointer;
	}

	.sessions__row:hover {
		background-color: var(--bg-panel-hover);
	}

	.sessions__cell {
		padding: 0.5rem 0.75rem;
		font-size: 0.875rem;
		color: var(--text-main);
		border-bottom: 1px solid var(--border-main);
	}

	.sessions__cell--right {
		text-align: right;
	}

	.sessions__cell--actions {
		display: flex;
		justify-content: flex-end;
		white-space: nowrap;
	}

	.sessions__table tr:last-child .sessions__cell {
		border-bottom: none;
	}

	.sessions__empty {
		text-align: center;
		color: var(--text-muted);
		font-size: 0.875rem;
		margin-top: 2rem;
	}

	.sessions__action-btn {
		padding: 0.25rem 0.5rem;
		border: none;
		border-radius: 0.25rem;
		font-size: 0.75rem;
		font-weight: 500;
		cursor: pointer;
		margin-right: 0.25rem;
	}

	.sessions__action-btn--edit {
		color: var(--indigo-main);
		background-color: var(--bg-panel-hover);
	}

	.sessions__action-btn--edit:hover {
		background-color: var(--border-main);
		color: var(--indigo-main);
	}

	.sessions__action-btn--delete {
		color: var(--red-main);
		background-color: var(--bg-panel-hover);
	}

	.sessions__action-btn--delete:hover {
		background-color: var(--red-main);
		color: white;
	}
</style>