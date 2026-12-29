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

	// --- Log session data ---
	let logOpen = $state(false);
	let logChapter = $state('');
	let logStart = $state('');
	let logEnd = $state('');
	let logHours = $state('');
	let logNote = $state('');
	let logRating = $state('5');
	let logWorkType = $state('reading_script');

	// --- Plan session data ---
	let planOpen = $state(false);
	let planChapter = $state('');
	let planStart = $state('');
	let planEnd = $state('');
	let planHours = $state('');
	let planNote = $state('');
	let planRating = $state('5');
	let planWorkType = $state('reading_script');

	// --- Edit session data ---
	let editSessionId = $state<string | null>(null);
	let editPending = $state(false);
	let editingSession: Session | null = null;
	let editChapter = $state('');
	let editStart = $state('');
	let editEnd = $state('');
	let editHours = $state('');
	let editNote = $state('');
	let editRating = $state('5');
	let editWorkType = $state('reading_script');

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

	function updateHours(start: string, end: string): string {
		if (!start || !end) return '';
		const s = new Date(start);
		const e = new Date(end);
		if (e > s) {
			return ((e.getTime() - s.getTime()) / (1000 * 60 * 60)).toString();
		}
		return '';
	}

	async function submitSession(mode: 'log' | 'plan') {
		if (mode === 'plan') {
			const today = new Date();
			today.setHours(0, 0, 0, 0);
			if (new Date(planStart) < today) {
				error = 'Plan sessions can only be scheduled for future dates';
				return;
			}
		}
		error = undefined;
		loading = true;
		try {
			const chapter = mode === 'log' ? logChapter : planChapter;
			const start = mode === 'log' ? logStart : planStart;
			const end = mode === 'log' ? logEnd : planEnd;
			const hours = mode === 'log' ? logHours : planHours;
			const note = mode === 'log' ? logNote : planNote;
			const rating = mode === 'log' ? logRating : planRating;
			const workType = mode === 'log' ? logWorkType : planWorkType;

			await pb.collection('session').create({
				chapter,
				start_date: start,
				end_date: end,
				hours: parseFloat(hours || '0'),
				note,
				rating: parseInt(rating, 10),
				work_type: workType,
			});

			if (mode === 'log') {
				logChapter = logStart = logEnd = logHours = logNote = '';
				logRating = '5';
				logWorkType = 'reading_script';
				logOpen = false;
			} else {
				planChapter = planStart = planEnd = planHours = planNote = '';
				planRating = '5';
				planWorkType = 'reading_script';
				planOpen = false;
			}
			await loadSessions();
		} catch (e: any) {
			error = e.response?.message || e.message || 'Failed to create session';
		} finally {
			loading = false;
		}
	}

	function chapterLabel(ch: Chapter | undefined) {
		if (!ch) return '-';
		return `${ch.number} — ${ch.title}`;
	}

	async function startEditSession(s: Session) {
		editingSession = s;
		editSessionId = s.id;
		editChapter = s.chapter ?? '';
		editStart = s.start_date ?? '';
		editEnd = s.end_date ?? '';
		editHours = String(s.hours ?? '');
		editNote = s.note ?? '';
		editRating = String(s.rating ?? 5);
		editWorkType = s.work_type ?? 'reading_script';
	}

	async function updateExistingSession() {
		if (!editSessionId) return;
		editPending = true;
		error = undefined;
		try {
			await pb.collection('session').update(editSessionId, {
				chapter: editChapter,
				start_date: editStart,
				end_date: editEnd,
				hours: parseFloat(editHours || '0'),
				note: editNote,
				rating: parseInt(editRating, 10),
				work_type: editWorkType,
			});
			editSessionId = null;
			editingSession = null;
			await loadSessions();
		} catch (e: any) {
			error = e.response?.message || e.message || 'Failed to update session';
		} finally {
			editPending = false;
		}
	}

	async function softDelete(id: string) {
		if (!confirm('Delete this session?')) return;
		try {
			await pb.collection('session').update(id, { deleted: true, source: 'user' });
			await loadSessions();
		} catch (e: any) {
			error = e.response?.message || e.message || 'Failed to delete session';
		}
	}
</script>

<div class="sessions">
	<h1 class="sessions__heading">Sessions</h1>

	<div class="sessions__actions">
		<button
			class="sessions__action sessions__action--log"
			onclick={() => {
				logOpen = true;
				logStart = new Date().toISOString().slice(0, 16);
				logEnd = new Date(Date.now() + 60 * 60 * 1000).toISOString().slice(0, 16);
				logHours = updateHours(logStart, logEnd);
			}}
		>
			Log session
		</button>
		<button
			class="sessions__action sessions__action--plan"
			onclick={() => {
				planOpen = true;
			}}
		>
			Plan session
		</button>
	</div>

	{#if error}<p class="sessions__error">{error}</p>{/if}

	{#if logOpen}
		<div class="sessions__mask">
			<h2 class="sessions__mask-title">Log session</h2>
			<form onsubmit={(e) => { e.preventDefault(); submitSession('log'); }} class="sessions__form">
				<div class="sessions__form-row">
					<div class="sessions__form-group">
						<label class="sessions__form-label">Chapter</label>
						<select class="sessions__form-select" bind:value={logChapter}>
							<option value="">Select chapter...</option>
							{#each chapters as ch}
								<option value={ch.id}>{chapterLabel(ch)}</option>
							{/each}
						</select>
					</div>
					<div class="sessions__form-group">
						<label class="sessions__form-label">Start</label>
						<input type="datetime-local" class="sessions__form-input" bind:value={logStart} oninput={() => { logHours = updateHours(logStart, logEnd); }} />
					</div>
					<div class="sessions__form-group">
						<label class="sessions__form-label">End</label>
						<input type="datetime-local" class="sessions__form-input" bind:value={logEnd} oninput={() => { logHours = updateHours(logStart, logEnd); }} />
					</div>
				</div>
				<div class="sessions__form-group">
					<label class="sessions__form-label">Hours</label>
					<input type="number" class="sessions__form-input" step="0.25" bind:value={logHours} />
					<span class="sessions__form-hint">Auto-calculated from start/end; editable.</span>
				</div>
				<div class="sessions__form-row">
					<div class="sessions__form-group">
						<label class="sessions__form-label">Note</label>
						<textarea class="sessions__form-textarea" bind:value={logNote} rows="2"></textarea>
					</div>
				</div>
				<div class="sessions__form-row">
					<div class="sessions__form-group">
						<label class="sessions__form-label">Rating (1-5)</label>
						<select class="sessions__form-select" bind:value={logRating}>
							<option value="5">5 — Excellent</option>
							<option value="4">4 — Good</option>
							<option value="3">3 — Neutral</option>
							<option value="2">2 — Poor</option>
							<option value="1">1 — Bad</option>
						</select>
					</div>
					<div class="sessions__form-group">
						<label class="sessions__form-label">Work type</label>
						<select class="sessions__form-select" bind:value={logWorkType}>
							{#each workTypes as wt}
								<option value={wt}>{wt.replace(/_/g, ' ')}</option>
							{/each}
						</select>
					</div>
				</div>
				<div class="sessions__form-actions">
					<button type="submit" class="sessions__form-submit"
						>{#if loading}Logging...{:else}Log session{/if}</button
					>
					<button type="button" class="sessions__form-cancel" onclick={() => (logOpen = false)}>Cancel</button>
				</div>
			</form>
		</div>
	{/if}

	{#if planOpen}
		<div class="sessions__mask">
			<h2 class="sessions__mask-title">Plan session</h2>
			<form onsubmit={(e) => { e.preventDefault(); submitSession('plan'); }} class="sessions__form">
				<div class="sessions__form-row">
					<div class="sessions__form-group">
						<label class="sessions__form-label">Chapter</label>
						<select class="sessions__form-select" bind:value={planChapter}>
							<option value="">Select chapter...</option>
							{#each chapters as ch}
								<option value={ch.id}>{chapterLabel(ch)}</option>
							{/each}
						</select>
					</div>
					<div class="sessions__form-group">
						<label class="sessions__form-label">Start (future dates only)</label>
						<input type="datetime-local" class="sessions__form-input" bind:value={planStart} />
					</div>
					<div class="sessions__form-group">
						<label class="sessions__form-label">End</label>
						<input type="datetime-local" class="sessions__form-input" bind:value={planEnd} oninput={() => { planHours = updateHours(planStart, planEnd); }} />
					</div>
				</div>
				<div class="sessions__form-group">
					<label class="sessions__form-label">Hours</label>
					<input type="number" class="sessions__form-input" step="0.25" bind:value={planHours} />
				</div>
				<div class="sessions__form-row">
					<div class="sessions__form-group">
						<label class="sessions__form-label">Note</label>
						<textarea class="sessions__form-textarea" bind:value={planNote} rows="2"></textarea>
					</div>
				</div>
				<div class="sessions__form-row">
					<div class="sessions__form-group">
						<label class="sessions__form-label">Work type</label>
						<select class="sessions__form-select" bind:value={planWorkType}>
							{#each workTypes as wt}
								<option value={wt}>{wt.replace(/_/g, ' ')}</option>
							{/each}
						</select>
					</div>
					<div class="sessions__form-group">
						<label class="sessions__form-label">Rating (1-5)</label>
						<select class="sessions__form-select" bind:value={planRating}>
							<option value="5">5 — Excellent</option>
							<option value="4">4 — Good</option>
							<option value="3">3 — Neutral</option>
							<option value="2">2 — Poor</option>
							<option value="1">1 — Bad</option>
						</select>
					</div>
				</div>
				<div class="sessions__form-actions">
					<button type="submit" class="sessions__form-submit"
						>{#if loading}Planning...{:else}Plan session{/if}</button
					>
					<button type="button" class="sessions__form-cancel" onclick={() => (planOpen = false)}>Cancel</button>
				</div>
			</form>
		</div>
	{/if}

	{#if editingSession}
		<div class="sessions__mask">
			<h2 class="sessions__mask-title">Edit session</h2>
			<form onsubmit={(e) => { e.preventDefault(); updateExistingSession(); }} class="sessions__form">
				<div class="sessions__form-row">
					<div class="sessions__form-group">
						<label class="sessions__form-label">Chapter</label>
						<select class="sessions__form-select" bind:value={editChapter}>
							<option value="">Select chapter...</option>
							{#each chapters as ch}
								<option value={ch.id}>{chapterLabel(ch)}</option>
							{/each}
						</select>
					</div>
					<div class="sessions__form-group">
						<label class="sessions__form-label">Start</label>
						<input type="datetime-local" class="sessions__form-input" bind:value={editStart} oninput={() => { editHours = updateHours(editStart, editEnd); }} />
					</div>
					<div class="sessions__form-group">
						<label class="sessions__form-label">End</label>
						<input type="datetime-local" class="sessions__form-input" bind:value={editEnd} oninput={() => { editHours = updateHours(editStart, editEnd); }} />
					</div>
				</div>
				<div class="sessions__form-group">
					<label class="sessions__form-label">Hours</label>
					<input type="number" class="sessions__form-input" step="0.25" bind:value={editHours} />
				</div>
				<div class="sessions__form-row">
					<div class="sessions__form-group">
						<label class="sessions__form-label">Note</label>
						<textarea class="sessions__form-textarea" bind:value={editNote} rows="2"></textarea>
					</div>
				</div>
				<div class="sessions__form-row">
					<div class="sessions__form-group">
						<label class="sessions__form-label">Work type</label>
						<select class="sessions__form-select" bind:value={editWorkType}>
							{#each workTypes as wt}
								<option value={wt}>{wt.replace(/_/g, ' ')}</option>
							{/each}
						</select>
					</div>
					<div class="sessions__form-group">
						<label class="sessions__form-label">Rating (1-5)</label>
						<select class="sessions__form-select" bind:value={editRating}>
							<option value="5">5 — Excellent</option>
							<option value="4">4 — Good</option>
							<option value="3">3 — Neutral</option>
							<option value="2">2 — Poor</option>
							<option value="1">1 — Bad</option>
						</select>
					</div>
				</div>
				<div class="sessions__form-actions">
					<button type="submit" class="sessions__form-submit"
						>{#if editPending}Saving...{:else}Save{/if}</button
					>
					<button type="button" class="sessions__form-cancel" onclick={() => { editSessionId = null; editingSession = null; }} >Cancel</button>
					<button type="button" class="sessions__form-delete" onclick={() => { softDelete(editingSession!.id); editSessionId = null; editingSession = null; }}>Delete</button>
				</div>
			</form>
		</div>
	{/if}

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
						<td class="sessions__cell sessions__cell--right"
							>{formatDateTime(s.start_date)}</td
						>
						<td class="sessions__cell sessions__cell--right"
							>{formatDateTime(s.end_date)}</td
						>
						<td class="sessions__cell sessions__cell--right">{s.hours}</td>
						<td class="sessions__cell sessions__cell--right">{s.rating}</td>
						<td class="sessions__cell">{s.work_type.replace(/_/g, ' ')}</td>
						<td class="sessions__cell">{s.note}</td>
						<td class="sessions__cell sessions__cell--actions">
							<button class="sessions__action-btn sessions__action-btn--edit" onclick={(ev) => { ev.stopPropagation(); startEditSession(s); }}>
								Edit
							</button>
							<button class="sessions__action-btn sessions__action-btn--delete" onclick={(ev) => { ev.stopPropagation(); softDelete(s.id); }}>
								Delete
							</button>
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

	.sessions__mask {
		background-color: var(--bg-panel);
		border: 1px solid var(--border-main);
		border-radius: 0.5rem;
		padding: 1.5rem;
		margin-bottom: 1.5rem;
	}

	.sessions__mask-title {
		font-size: 1.125rem;
		font-weight: 600;
		color: var(--text-main);
		margin-bottom: 1rem;
	}

	.sessions__form {
		display: flex;
		flex-direction: column;
		gap: 1rem;
	}

	.sessions__form-row {
		display: grid;
		grid-template-columns: repeat(auto-fit, minmax(200px, 1fr));
		gap: 1rem;
	}

	.sessions__form-group {
		display: flex;
		flex-direction: column;
		gap: 0.25rem;
	}

	.sessions__form-label {
		font-size: 0.875rem;
		font-weight: 500;
		color: var(--text-main);
	}

	.sessions__form-input {
		width: 100%;
		padding: 0.5rem 0.75rem;
		background-color: var(--bg-input);
		border: 1px solid var(--border-main);
		border-radius: 0.375rem;
		color: var(--text-main);
		font-size: 0.875rem;
	}

	.sessions__form-select {
		width: 100%;
		padding: 0.5rem 0.75rem;
		background-color: var(--bg-input);
		border: 1px solid var(--border-main);
		border-radius: 0.375rem;
		color: var(--text-main);
		font-size: 0.875rem;
		cursor: pointer;
	}

	.sessions__form-textarea {
		width: 100%;
		padding: 0.5rem 0.75rem;
		background-color: var(--bg-input);
		border: 1px solid var(--border-main);
		border-radius: 0.375rem;
		color: var(--text-main);
		font-size: 0.875rem;
		resize: vertical;
	}

	.sessions__form-hint {
		font-size: 0.75rem;
		color: var(--text-muted);
	}

	.sessions__form-actions {
		display: flex;
		gap: 0.5rem;
	}

	.sessions__form-submit {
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

	.sessions__form-submit:hover {
		background-color: var(--indigo-hover);
	}

	.sessions__form-cancel {
		padding: 0.75rem 1.25rem;
		background-color: var(--bg-panel-hover);
		color: var(--text-muted);
		border: none;
		border-radius: 0.375rem;
		font-size: 0.875rem;
		font-weight: 500;
		cursor: pointer;
		text-decoration: none;
	}

	.sessions__form-cancel:hover {
		background-color: var(--border-main);
		color: var(--text-main);
	}

	.sessions__form-delete {
		padding: 0.75rem 1.25rem;
		background-color: var(--bg-panel-hover);
		color: var(--red-main);
		border: none;
		border-radius: 0.375rem;
		font-size: 0.875rem;
		font-weight: 500;
		cursor: pointer;
	}

	.sessions__form-delete:hover {
		background-color: var(--red-main);
		color: white;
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