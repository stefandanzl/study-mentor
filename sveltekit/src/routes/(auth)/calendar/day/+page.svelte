<script lang="ts">
	import { onMount } from 'svelte';
	import { pb } from '$lib/pocketbase';
	import { formatDate, formatDateTime } from '$lib/utils';
	import { goto } from '$app/navigation';

	// Day view hours: start at 08:00, end at 22:00
	const START_HOUR = 8;
	const END_HOUR = 22;
	const STEP_MIN = 30;

	let date = $state<string>(new Date().toISOString().slice(0, 10));
	let loading = $state(false);
	let error = $state<string | undefined>(undefined);

	// Generate time slots for the day (30-min increments from START_HOUR to END_HOUR)
	let timeSlots = $state<{ start: string; end: string }[]>([]);

	onMount(() => {
		const params = new URL(window.location.href).pathname.split('/');
		const dayParam = params[params.length - 1];
		if (dayParam && dayParam !== '') {
			date = dayParam;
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

	async function loadSession() {
		loading = true;
		error = undefined;
		try {
			const sessions = await pb.collection('session').getFullList({
				filter: `deleted = false && start_date >= '${date}T00:00:00.000Z' && start_date < '${date}T23:59:59.999Z'`,
				expand: 'chapter',
			});
			console.log('Sessions for', date, ':', sessions.length);
		} catch (e: any) {
			error = e.response?.message || e.message || 'Failed to load sessions';
		} finally {
			loading = false;
		}
	}

	async function loadEvent() {
		loading = true;
		error = undefined;
		try {
			const events = await pb.collection('event').getFullList({
				filter: `deleted = false && start_date >= '${date}T00:00:00.000Z' && start_date < '${date}T23:59:59.999Z'`,
			});
			console.log('Events for', date, ':', events.length);
		} catch (e: any) {
			error = e.response?.message || e.message || 'Failed to load events';
		} finally {
			loading = false;
		}
	}

	async function loadExam() {
		loading = true;
		error = undefined;
		try {
			const exams = await pb.collection('exam_date').getFullList({
				filter: `deleted = false && start_date >= '${date}T00:00:00.000Z' && start_date < '${date}T23:59:59.999Z'`,
			});
			console.log('Exam dates for', date, ':', exams.length);
		} catch (e: any) {
			error = e.response?.message || e.message || 'Failed to load exam dates';
		} finally {
			loading = false;
		}
	}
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
						<span class="calendar__empty">—</span>
					</td>
					<td class="calendar__cell calendar__cell--session">
						<span class="calendar__empty">—</span>
					</td>
					<td class="calendar__cell calendar__cell--exam">
						<span class="calendar__empty">—</span>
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

	.calendar__tbody tr {
		border-bottom: 1px solid var(--border-main);
	}

	.calendar__tbody tr:last-child {
		border-bottom: none;
	}

	.calendar__row--today {
		background-color: var(--indigo-light);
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
</style>