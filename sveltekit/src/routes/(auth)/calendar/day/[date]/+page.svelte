<script lang="ts">
	import { page } from '$app/state';
	import { pb } from '$lib/pocketbase';
	import { formatDate, formatDateTime, toDateInput, toIsoFromLocal } from '$lib/utils';
	import { goto } from '$app/navigation';

	// Day view hours: start at 08:00, end at 22:00
	const START_HOUR = 8;
	const END_HOUR = 22;
	const STEP_MIN = 30;

	const dateParam = $derived(page.params.date);
	let date = $state<string>(dateParam ?? new Date().toISOString().slice(0, 10));
	let loading = $state(false);
	let error = $state<string | undefined>(undefined);

	// Generate time slots for the day (30-min increments from START_HOUR to END_HOUR)
	let timeSlots = $state<{ start: string; end: string }[]>([]);

	$effect(() => {
		if (dateParam) {
			date = dateParam;
		}
		generateTimeSlots();
	});

	function generateTimeSlots() {
		const slots: { start: string; end: string }[] = [];
		for (let h = START_HOUR; h < END_HOUR; h++) {
			for (let m = 0; m < 60; m += STEP_MIN) {
				const start = `${String(h).padStart(2, '0')}:${String(m).padStart(2, '0')}`;
				const endMin = m + STEP_MIN;
				let endH = h;
				let endM = endMin;
				if (endM >= 60) {
					endM -= 60;
					endH += 1;
				}
				const end = `${String(endH).padStart(2, '0')}:${String(endM).padStart(2, '0')}`;
				slots.push({ start, end });
			}
		}
		timeSlots = slots;
	}

	async function loadSessions() {
		loading = true;
		error = undefined;
		try {
			const sessions = await pb.collection('session').getFullList({
				filter: `deleted = false && start_date >= '${date}T00:00:00.000Z' && start_date < '${date}T23:59:59.999Z'`,
				expand: 'chapter',
			});
			console.log('Sessions for', date, ':', sessions.length);
			return sessions;
		} catch (e: any) {
			error = e.response?.message || e.message || 'Failed to load sessions';
			return [];
		} finally {
			loading = false;
		}
	}

	async function loadEvents() {
		loading = true;
		error = undefined;
		try {
			const events = await pb.collection('event').getFullList({
				filter: `deleted = false && start_date >= '${date}T00:00:00.000Z' && start_date < '${date}T23:59:59.999Z'`,
			});
			console.log('Events for', date, ':', events.length);
			return events;
		} catch (e: any) {
			error = e.response?.message || e.message || 'Failed to load events';
			return [];
		} finally {
			loading = false;
		}
	}

	async function loadExams() {
		loading = true;
		error = undefined;
		try {
			const exams = await pb.collection('exam_date').getFullList({
				filter: `deleted = false && start_date >= '${date}T00:00:00.000Z' && start_date < '${date}T23:59:59.999Z'`,
			});
			console.log('Exam dates for', date, ':', exams.length);
			return exams;
		} catch (e: any) {
			error = e.response?.message || e.message || 'Failed to load exam dates';
			return [];
		} finally {
			loading = false;
		}
	}

	let sessions: any[] = $state([]);
	let events: any[] = $state([]);
	let exams: any[] = $state([]);

	$effect(() => {
		Promise.all([loadSessions(), loadEvents(), loadExams()]).then(([s, e, x]) => {
			sessions = s;
			events = e;
			exams = x;
		});
	});
</script>

<div class="calendar">
	<h1 class="calendar__heading">Day: {formatDate(date)}</h1>

	{#if error}<p class="calendar__error">{error}</p>{/if}

	<table class="calendar__table">
		<thead>
			<tr>
				<th class="calendar__th calendar__th--time">Time</th>
				<th class="calendar__th calendar__th--event">Event</th>
				<th class="calendar__th calendar__th--session">Session</th>
				<th class="calendar__th calendar__th--exam">Exam</th>
			</tr>
		</thead>
		<tbody>
			{#each timeSlots as slot}
				<tr>
					<td class="calendar__cell calendar__cell--time">{slot.start} – {slot.end}</td>
					<td class="calendar__cell calendar__cell--event">
						{#each events as ev}
							{#if new Date(ev.start_date).toISOString().slice(0, 16).slice(0, 13) === `${date}T${slot.start.split(':')[0]}`}
								<a href="/events/{ev.id}" class="calendar__list-item calendar__list-item--event">{ev.title}</a>
							{/if}
						{/each}
						{#if events.length === 0}<span class="calendar__empty">—</span>{/if}
					</td>
					<td class="calendar__cell calendar__cell--session">
						{#each sessions as s}
							{#if new Date(s.start_date).toISOString().slice(0, 13) === `${date}T${slot.start.split(':')[0]}`}
								<div class="calendar__list-item calendar__list-item--event">{s.expand?.chapter?.title || s.chapter}</div>
							{/if}
						{/each}
						{#if sessions.length === 0}<span class="calendar__empty">—</span>{/if}
					</td>
					<td class="calendar__cell calendar__cell--exam">
						{#each exams as x}
							{#if new Date(x.start_date).toISOString().slice(0, 13) === `${date}T${slot.start.split(':')[0]}`}
								<div class="calendar__list-item calendar__list-item--exam">{x.title || x.details}</div>
							{/if}
						{/each}
						{#if exams.length === 0}<span class="calendar__empty">—</span>{/if}
					</td>
				</tr>
			{/each}
		</tbody>
	</table>
</div>

<style>
	.calendar {
		max-width: 72rem;
		margin: 0 auto;
		padding: 1.5rem;
	}

	.calendar__heading {
		font-size: 1.5rem;
		font-weight: 500;
		color: var(--text-main);
		margin-bottom: 1rem;
	}

	.calendar__error {
		color: var(--red-main);
		font-size: 0.875rem;
		margin-bottom: 1rem;
	}

	.calendar__table {
		width: 100%;
		border-collapse: collapse;
		font-size: 0.875rem;
		color: var(--text-main);
		background-color: var(--bg-panel);
		border: 1px solid var(--border-main);
		border-radius: 0.5rem;
		overflow: hidden;
	}

	.calendar__thead {
		background-color: var(--bg-panel-hover);
	}

	.calendar__head-row {
		border-bottom: 1px solid var(--border-main);
	}

	.calendar__th {
		padding: 0.75rem 1rem;
		font-size: 0.75rem;
		font-weight: 600;
		color: var(--text-muted);
		text-transform: uppercase;
		letter-spacing: 0.05em;
		text-align: left;
		vertical-align: top;
	}

	.calendar__th--date {
		width: 150px;
	}

	.calendar__tbody tr {
		border-bottom: 1px solid var(--border-main);
	}

	.calendar__tbody tr:last-child {
		border-bottom: none;
	}

	.calendar__row--today {
		background-color: var(--indigo-light);
	}

	.calendar__row--weekend {
		background-color: var(--border-muted);
	}

	.calendar__cell {
		padding: 0.75rem 1rem;
		vertical-align: top;
	}

	.calendar__cell--time {
		width: 120px;
		font-family: monospace;
		color: var(--text-muted);
	}

	.calendar__cell--event,
	.calendar__cell--session,
	.calendar__cell--exam {
		padding: 0.75rem 1rem;
	}

	.calendar__empty {
		color: var(--text-muted);
		font-style: italic;
	}

	.calendar__list-item {
		padding: 0.25rem 0.5rem;
		border-radius: 0.25rem;
		font-size: 0.75rem;
		white-space: nowrap;
		overflow: hidden;
		text-overflow: ellipsis;
	}

	.calendar__list-item--event {
		color: var(--green-main);
		background-color: rgba(34, 197, 94, 0.1);
	}

	.calendar__list-item--exam {
		color: var(--red-main);
		background-color: rgba(239, 68, 68, 0.1);
	}
</style>