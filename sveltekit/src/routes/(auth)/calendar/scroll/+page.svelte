<script lang="ts">
	import dayjs from 'dayjs';
	import { onMount } from 'svelte';

	import { pb } from '$lib/pocketbase';
	import { formatDate, formatMonth } from '$lib/utils';

	type DateRow = {
		date: string;
		monthKey: string;
		dayName: string;
		dayOfWeek: number;
		isWeekend: boolean;
		isToday: boolean;
		events: any[];
		checkpoints: any[];
		slots: any[];
		exams: any[];
	};

	let rows = $state<DateRow[]>([]);
	let loading = $state(false);
	let error = $state<string | undefined>(undefined);
	let offsetDays = $state(0);
	const windowDays = 30;
	let loadedAll = $state(false);

	const today = dayjs().format('YYYY-MM-DD');

	let sentinel: HTMLDivElement | null = null;

	$effect(() => {
		if (!sentinel) return;
		const observer = new IntersectionObserver(
			(entries) => {
				if (entries[0]?.isIntersecting && !loading && !loadedAll) {
					loadMore();
				}
			},
			{ threshold: 0.1 },
		);
		observer.observe(sentinel);
		return () => observer.disconnect();
	});

	onMount(async () => {
		await loadMore();
	});

	async function loadMore() {
		if (loading || loadedAll) return;
		loading = true;
		error = undefined;

		const startDate = dayjs(today).add(offsetDays, 'day').format('YYYY-MM-DD');
		const endDate = dayjs(today)
			.add(offsetDays + windowDays - 1, 'day')
			.format('YYYY-MM-DD');

		console.log('[calendar] load window', startDate, '→', endDate);

		try {
			const calendar = await pb.collection('calendar').getFullList({
				filter: `deleted = false && date_value >= '${startDate}' && date_value <= '${endDate}'`,
			});

			console.log('[calendar] window rows:', calendar.length);

			if (calendar.length === 0) {
				loadedAll = true;
				loading = false;
				return;
			}

			const dateValues = calendar.map((c: any) => c.date_value);
			const rangeStart = dateValues[0];
			const rangeEnd = dateValues[dateValues.length - 1];

			const [events, checkpoints, slots, exams] = await Promise.all([
				pb.collection('event').getFullList({
					filter: `deleted = false && start_date >= '${rangeStart}' && start_date <= '${rangeEnd}'`,
				}),
				pb.collection('checkpoint').getFullList({
					filter: `deleted = false && datum >= '${rangeStart}' && datum <= '${rangeEnd}'`,
				}),
				pb.collection('rotation_slot').getFullList({
					filter: `deleted = false && datum >= '${rangeStart}' && datum <= '${rangeEnd}'`,
				}),
				pb.collection('exam_date').getFullList({
					filter: `deleted = false && start_date >= '${rangeStart}' && start_date <= '${rangeEnd}'`,
				}),
			]);

			console.log('[calendar] related:', {
				events: events.length,
				checkpoints: checkpoints.length,
				slots: slots.length,
				exams: exams.length,
			});

			const eventsByDate = groupByDate(events, 'start_date');
			const checkpointsByDate = groupByDate(checkpoints, 'datum');
			const slotsByDate = groupByDate(slots, 'datum');
			const examsByDate = groupByDate(exams, 'start_date');

			for (const cal of calendar) {
				const dv = cal.date_value;
				const d = dayjs(dv);
				const dayName = d.format('ddd');
				const dow = d.day() === 0 ? 7 : d.day();

				rows.push({
					date: dv,
					monthKey: d.format('YYYY-MM'),
					dayName,
					dayOfWeek: dow,
					isWeekend: cal.is_weekend === true || dow >= 6,
					isToday: dv === today,
					events: eventsByDate[dv] || [],
					checkpoints: checkpointsByDate[dv] || [],
					slots: slotsByDate[dv] || [],
					exams: examsByDate[dv] || [],
				});
			}

			offsetDays += windowDays;
			console.log('[calendar] total rows:', rows.length);
		} catch (e: any) {
			console.error('[calendar] FAILED:', e.response?.message || e.message || e);
			error = e.response?.message || e.message || 'Failed to load calendar';
		} finally {
			loading = false;
		}
	}

	function groupByDate(records: any[], dateField: string): Record<string, any[]> {
		const grouped: Record<string, any[]> = {};
		for (const r of records) {
			const d = String(r[dateField]).slice(0, 10); // Normalise: strip " 00:00:00.000Z"
			if (!grouped[d]) grouped[d] = [];
			grouped[d].push(r);
		}
		return grouped;
	}
</script>

<div class="calendar">
	<h1 class="calendar__heading">Calendar</h1>

	<table class="calendar__table">
		<thead class="calendar__thead">
			<tr class="calendar__head-row">
				<th class="calendar__th calendar__th--date">Date</th>
				<th class="calendar__th calendar__th--event">Events</th>
				<th class="calendar__th calendar__th--checkpoint">Checkpoints</th>
				<th class="calendar__th calendar__th--slots">Slots</th>
				<th class="calendar__th calendar__th--exam">Exams</th>
			</tr>
		</thead>
		<tbody class="calendar__tbody">
			{#each rows as row, i}
				{#if i === 0 || row.monthKey !== rows[i - 1]?.monthKey}
					<tr class="calendar__month-row">
						<td colspan="5" class="calendar__month-cell">{formatMonth(row.date)}</td>
					</tr>
				{/if}
				<tr
					class="calendar__row"
					class:calendar__row--today={row.isToday}
					class:calendar__row--weekend={row.isWeekend}
				>
					<td class="calendar__cell calendar__cell--date">
						<span class="calendar__day-name">{row.dayName}</span>
						<span class="calendar__date-value">{formatDate(row.date)}</span>
					</td>
					<td class="calendar__cell calendar__cell--event">
						{#if row.events.length > 0}
							<ul class="calendar__list">
								{#each row.events as e}
									<li>
										<a
											href="/events/{e.id}"
											class="calendar__list-item calendar__list-item--event calendar__list-link"
										>
											{e.title}
										</a>
									</li>
								{/each}
							</ul>
						{:else}
							<span class="calendar__empty">—</span>
						{/if}
					</td>
					<td class="calendar__cell calendar__cell--checkpoint">
						{#if row.checkpoints.length > 0}
							<ul class="calendar__list">
								{#each row.checkpoints as c}
									<li class="calendar__list-item calendar__list-item--checkpoint">
										{c.target_percent}%
									</li>
								{/each}
							</ul>
						{:else}
							<span class="calendar__empty">—</span>
						{/if}
					</td>
					<td class="calendar__cell calendar__cell--slots">
						{#if row.slots.length > 0}
							<ul class="calendar__list">
								{#each row.slots as s}
									<li class="calendar__list-item calendar__list-item--slot">{s.slot}</li>
								{/each}
							</ul>
						{:else}
							<span class="calendar__empty">—</span>
						{/if}
					</td>
					<td class="calendar__cell calendar__cell--exam">
						{#if row.exams.length > 0}
							<ul class="calendar__list">
								{#each row.exams as x}
									<li class="calendar__list-item calendar__list-item--exam">
										{x.title || x.details}
									</li>
								{/each}
							</ul>
						{:else}
							<span class="calendar__empty">—</span>
						{/if}
					</td>
				</tr>
			{/each}
		</tbody>
	</table>

	<div class="calendar__sentinel" bind:this={sentinel} data-sentinel></div>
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

	.calendar__month-row td {
		border-bottom: 1px solid var(--border-main);
	}

	.calendar__month-cell {
		padding: 0.75rem 1rem;
		font-size: 0.875rem;
		font-weight: 600;
		color: var(--text-main);
		background-color: var(--bg-panel-hover);
		border-bottom: 2px solid var(--border-main);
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

	.calendar__cell--date {
		width: 150px;
		white-space: nowrap;
	}

	.calendar__day-name {
		font-size: 0.75rem;
		color: var(--text-muted);
		font-weight: 500;
	}

	.calendar__date-value {
		font-family: monospace;
		font-size: 0.875rem;
		color: var(--text-main);
	}

	.calendar__row--today .calendar__date-value {
		color: var(--indigo-main);
		font-weight: 700;
	}

	.calendar__row--today .calendar__day-name {
		color: var(--indigo-main);
		font-weight: 700;
	}

	.calendar__row--today .calendar__cell--date {
		background-color: rgba(99, 102, 241, 0.1);
	}

	.calendar__list {
		list-style: none;
		padding: 0;
		margin: 0;
		display: flex;
		flex-direction: column;
		gap: 0.25rem;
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

	.calendar__list-item--checkpoint {
		color: var(--indigo-main);
		background-color: rgba(99, 102, 241, 0.1);
	}

	.calendar__list-item--slot {
		color: var(--text-muted);
		background-color: rgba(107, 114, 128, 0.1);
	}

	.calendar__list-item--exam {
		color: var(--red-main);
		background-color: rgba(239, 68, 68, 0.1);
	}

	.calendar__empty {
		color: var(--text-light);
		font-style: italic;
	}

	.calendar__sentinel {
		height: 4rem;
		width: 100%;
	}
</style>