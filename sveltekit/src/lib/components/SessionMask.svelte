<script lang="ts">
	import type { RecordModel } from 'pocketbase';

	import { toDateTimeLocalInput, toIsoFromLocal } from '$lib/utils';

	type Chapter = RecordModel & {
		title: string;
		number: string;
		course?: string;
	};

	type Mode = 'log' | 'plan' | 'edit';

	type SessionData = Chapter & RecordModel & {
		start_date?: string;
		end_date?: string;
		hours?: number;
		note?: string;
		rating?: number;
		work_type?: string;
		id?: string;
	};

	let { mode = 'log', chapters = [], session = undefined, onSubmit, onCancel, onDelete }: {
		mode?: Mode;
		chapters?: Chapter[];
		session?: SessionData;
		onSubmit?: (mode: Mode, data: Record<string, any>) => void;
		onCancel?: () => void;
		onDelete?: (id: string) => void;
	} = $props();

	// Form state
	let chapter = $state('');
	let start = $state('');
	let end = $state('');
	let hours = $state('');
	let note = $state('');
	let rating = $state('5');
	let workType = $state('reading_script');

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

	$effect(() => {
		if (session) {
			chapter = session.chapter ?? '';
			start = toDateTimeLocalInput(session.start_date ?? '');
			end = toDateTimeLocalInput(session.end_date ?? '');
			hours = String(session.hours ?? '');
			note = session.note ?? '';
			rating = String(session.rating ?? 5);
			workType = session.work_type ?? 'reading_script';
		}
	});

	function chapterLabel(ch: Chapter | undefined) {
		if (!ch) return '-';
		return `${ch.number} — ${ch.title}`;
	}

	function updateHours(startVal: string, endVal: string): string {
		if (!startVal || !endVal) return '';
		const s = new Date(startVal);
		const e = new Date(endVal);
		if (e > s) {
			return ((e.getTime() - s.getTime()) / (1000 * 60 * 60)).toString();
		}
		return '';
	}

	function submit() {
		const data = {
			chapter,
			start_date: toIsoFromLocal(start),
			end_date: toIsoFromLocal(end),
			hours: parseFloat(hours || '0'),
			note,
			rating: mode === 'plan' ? undefined : parseInt(rating, 10),
			work_type: workType,
		};
		onSubmit?.(mode, data);
	}

	function cancel() {
		onCancel?.();
	}

	function handleDelete() {
		if (session?.id) {
			onDelete?.(session.id);
		}
	}
</script>

<div class="session-mask">
	{#if mode === 'log'}
		<h2 class="session-mask__title">Log session</h2>
	{:else if mode === 'plan'}
		<h2 class="session-mask__title">Plan session</h2>
	{:else}
		<h2 class="session-mask__title">Edit session</h2>
	{/if}

	<form onsubmit={(e) => { e.preventDefault(); submit(); }} class="session-mask__form">
		<div class="session-mask__form-row">
			<div class="session-mask__form-group">
				<label class="session-mask__form-label" for="session-chapter">Chapter</label>
				<select id="session-chapter" class="session-mask__form-select" bind:value={chapter} required>
					<option value="">Select chapter...</option>
					{#each chapters as ch}
						<option value={ch.id}>{chapterLabel(ch)}</option>
					{/each}
				</select>
			</div>
			<div class="session-mask__form-group">
				<label class="session-mask__form-label" for="session-start">Start</label>
				<input id="session-start" type="datetime-local" class="session-mask__form-input" bind:value={start} required oninput={() => { hours = updateHours(start, end); }} />
			</div>
			<div class="session-mask__form-group">
				<label class="session-mask__form-label" for="session-end">End</label>
				<input id="session-end" type="datetime-local" class="session-mask__form-input" bind:value={end} required oninput={() => { hours = updateHours(start, end); }} />
			</div>
		</div>

		<div class="session-mask__form-group">
			<label class="session-mask__form-label" for="session-hours">Hours</label>
			<input id="session-hours" type="number" class="session-mask__form-input" step="0.25" bind:value={hours} required />
			<span class="session-mask__form-hint">Auto-calculated from start/end; editable.</span>
		</div>

		<div class="session-mask__form-row">
			<div class="session-mask__form-group">
				<label class="session-mask__form-label" for="session-note">Note</label>
				<textarea id="session-note" class="session-mask__form-textarea" bind:value={note} rows="2"></textarea>
			</div>
		</div>

		{#if mode !== 'plan'}
			<div class="session-mask__form-row">
				<div class="session-mask__form-group">
					<label class="session-mask__form-label" for="session-rating">Rating (1-5)</label>
					<select id="session-rating" class="session-mask__form-select" bind:value={rating}>
						<option value="">No rating</option>
						<option value="5">5 — Excellent</option>
						<option value="4">4 — Good</option>
						<option value="3">3 — Neutral</option>
						<option value="2">2 — Poor</option>
						<option value="1">1 — Bad</option>
					</select>
				</div>
				<div class="session-mask__form-group">
					<label class="session-mask__form-label" for="session-worktype">Work type</label>
					<select id="session-worktype" class="session-mask__form-select" bind:value={workType} required>
						{#each workTypes as wt}
							<option value={wt}>{wt.replace(/_/g, ' ')}</option>
						{/each}
					</select>
				</div>
			</div>
		{/if}

		<div class="session-mask__form-actions">
			{#if mode === 'edit' && session}
				<button type="button" class="session-mask__form-btn session-mask__form-btn--cancel" onclick={cancel}>Cancel</button>
				<button type="button" class="session-mask__form-btn session-mask__form-btn--delete" onclick={handleDelete}>Delete</button>
				<button type="submit" class="session-mask__form-btn session-mask__form-btn--submit">Save</button>
			{:else}
				<button type="button" class="session-mask__form-btn session-mask__form-btn--cancel" onclick={cancel}>Cancel</button>
				<button type="submit" class="session-mask__form-btn session-mask__form-btn--submit">{mode === 'log' ? 'Log session' : 'Plan session'}</button>
			{/if}
		</div>
	</form>
</div>

<style>
	.session-mask {
		background-color: var(--bg-panel);
		border: 1px solid var(--border-main);
		border-radius: 0.5rem;
		padding: 1.5rem;
	}

	.session-mask__title {
		font-size: 1.125rem;
		font-weight: 600;
		color: var(--text-main);
		margin-bottom: 1rem;
	}

	.session-mask__form {
		display: flex;
		flex-direction: column;
		gap: 1rem;
	}

	.session-mask__form-row {
		display: grid;
		grid-template-columns: repeat(auto-fit, minmax(200px, 1fr));
		gap: 1rem;
	}

	.session-mask__form-group {
		display: flex;
		flex-direction: column;
		gap: 0.25rem;
	}

	.session-mask__form-label {
		font-size: 0.875rem;
		font-weight: 500;
		color: var(--text-main);
	}

	.session-mask__form-input,
	.session-mask__form-select,
	.session-mask__form-textarea {
		width: 100%;
		padding: 0.5rem 0.75rem;
		background-color: var(--bg-input);
		border: 1px solid var(--border-main);
		border-radius: 0.375rem;
		color: var(--text-main);
		font-size: 0.875rem;
	}

	.session-mask__form-textarea {
		resize: vertical;
	}

	.session-mask__form-hint {
		font-size: 0.75rem;
		color: var(--text-muted);
	}

	.session-mask__form-actions {
		display: flex;
		gap: 0.5rem;
	}

	.session-mask__form-btn {
		flex: 1;
		padding: 0.75rem;
		border: none;
		border-radius: 0.375rem;
		font-size: 0.875rem;
		font-weight: 500;
		cursor: pointer;
		text-decoration: none;
	}

	.session-mask__form-btn--cancel {
		background-color: var(--bg-panel-hover);
		color: var(--text-muted);
	}

	.session-mask__form-btn--cancel:hover {
		background-color: var(--border-main);
		color: var(--text-main);
	}

	.session-mask__form-btn--delete {
		background-color: var(--bg-panel-hover);
		color: var(--red-main);
	}

	.session-mask__form-btn--delete:hover {
		background-color: var(--red-main);
		color: white;
	}

	.session-mask__form-btn--submit {
		background-color: var(--indigo-main);
		color: white;
	}

	.session-mask__form-btn--submit:hover {
		background-color: var(--indigo-hover);
	}
</style>