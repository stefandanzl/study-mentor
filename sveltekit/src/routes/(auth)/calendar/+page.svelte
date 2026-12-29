<script lang="ts">
	import { onMount } from 'svelte';

	import { pb } from '$lib/pocketbase';

	type DateRow = {
		date: string;
		dayName: string;
		dayOfWeek: number;
		isWeekend: boolean;
		isToday: boolean;
		events: any[];
		checkpoints: any[];
		sessions: any[];
		exams: any[];
	};

	let rows = $state<DateRow[]>([]);
	let loading = $state(false);
	let loadedAll = $state(false);
	let offset = $state(0);
	const limit = 20;

	const today = new Date().toISOString().split('T')[0];

	onMount(async () => {
		await loadMore();
	});

	async function loadMore() {
		if (loading || loadedAll) return;
		loading = true;

		try {
			const calendar = await pb.collection('calendar').getFullList({
				filter: `deleted = false && date_value >= '${today}'`,
				sort: 'date_value',
				perPage: limit,
				page: Math.floor(offset / limit) + 1,
			});

			if (calendar.length === 0) {
				loadedAll = true;
				loading = false;
				return;
			}

			const dateValues = calendar.map((c: any) => c.date_value);

			const events = await pb.collection('event').getFullList({
				filter: `deleted = false && start_date >= '${dateValues[0]}' && start_date <= '${dateValues[dateValues.length - 1]}'`,
				sort: 'start_date',
			});

			const checkpoints = await pb.collection('checkpoint').getFullList({
				filter: `deleted = false && datum >= '${dateValues[0]}' && datum <= '${dateValues[dateValues.length - 1]}'`,
				sort: 'datum',
			});

			const sessions = await pb.collection('session').getFullList({
				filter: `deleted = false && start_date >= '${dateValues[0]}' && start_date <= '${dateValues[dateValues.length - 1]}'`,
				sort: 'start_date',
			});

			const exams = await pb.collection('exam_date').getFullList({
				filter: `deleted = false && start_date >= '${dateValues[0]}' && start_date <= '${dateValues[dateValues.length - 1]}'`,
				sort: 'start_date',
			});

			const eventsByDate = groupByDate(events, 'start_date');
			const checkpointsByDate = groupByDate(checkpoints, 'datum');
			const sessionsByDate = groupByDate(sessions, 'start_date');
			const examsByDate = groupByDate(exams, 'start_date');

			const todayStr = today;

			for (const cal of calendar) {
				const dv = cal.date_value;
				const d = new Date(dv);
				const dayName = d.toLocaleDateString('en-US', { weekday: 'short' });
				const dow = ((d.getDay() + 6) % 7) + 1;

				rows.push({
					date: dv,
					dayName,
					dayOfWeek: dow,
					isWeekend: cal.is_weekend === true || dow >= 6,
					isToday: dv === todayStr,
					events: eventsByDate[dv] || [],
					checkpoints: checkpointsByDate[dv] || [],
					sessions: sessionsByDate[dv] || [],
					exams: examsByDate[dv] || [],
				});
			}

			offset += limit;
			loadedAll = calendar.length < limit;
		} catch (e) {
			console.error('Failed to load calendar:', e);
		} finally {
			loading = false;
		}
	}

	function groupByDate(records: any[], dateField: string): Record<string, any[]> {
		const grouped: Record<string, any[]> = {};
		for (const r of records) {
			const d = r[dateField];
			if (!grouped[d]) grouped[d] = [];
			grouped[d].push(r);
		}
		return grouped;
	}
</script>

<div class="calendar">
	<h1 class="calendar__heading">Calendar</h1>

	<div class="calendar__legend">
		<span class="calendar__legend-item calendar__legend-item--today">Today</span>
		<span class="calendar__legend-item calendar__legend-item--weekend">Weekend</span>
		<span class="calendar__legend-item calendar__legend-item--event">Event</span>
		<span class="calendar__legend-item calendar__legend-item--checkpoint">Checkpoint</span>
		<span class="calendar__legend-item calendar__legend-item--session">Session</span>
		<span class="calendar__legend-item calendar__legend-item--exam">Exam</span>
	</div>

	<div class="calendar__content">
		{#each rows as row}
			<div
				class="calendar__row"
				class:calendar__row--today={row.isToday}
				class:calendar__row--weekend={row.isWeekend}
			>
				<div class="calendar__date">
					<span class="calendar__day-name">{row.dayName}</span>
					<span class="calendar__date-value">{row.date}</span>
				</div>

				<div class="calendar__columns">
					<div class="calendar__column calendar__column--event">
						{#if row.events.length > 0}
							<ul class="calendar__list">
								{#each row.events as e}
									<li class="calendar__list-item calendar__list-item--event">{e.title}</li>
								{/each}
							</ul>
						{:else}
							<span class="calendar__empty">—</span>
						{/if}
					</div>

					<div class="calendar__column calendar__column--checkpoint">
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
					</div>

					<div class="calendar__column calendar__column--session">
						{#if row.sessions.length > 0}
							<ul class="calendar__list">
								{#each row.sessions as s}
									<li class="calendar__list-item calendar__list-item--session">{s.note}</li>
								{/each}
							</ul>
						{:else}
							<span class="calendar__empty">—</span>
						{/if}
					</div>

					<div class="calendar__column calendar__column--exam">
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
					</div>
				</div>
			</div>
		{/each}
	</div>

	{#if loading}
		<div class="calendar__loading">Loading more...</div>
	{:else if !loadedAll}
		<button class="calendar__load-more" onclick={loadMore}>Load more days</button>
	{:else}
		<div class="calendar__done">All dates loaded</div>
	{/if}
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

	.calendar__legend {
		display: flex;
		gap: 1rem;
		align-items: center;
		margin-bottom: 1rem;
		flex-wrap: wrap;
	}

	.calendar__legend-item {
		display: flex;
		align-items: center;
		gap: 0.25rem;
		font-size: 0.75rem;
		color: var(--text-muted);
	}

	.calendar__legend-item--today {
		color: var(--indigo-main);
	}

	.calendar__legend-item--weekend {
		color: var(--red-main);
	}

	.calendar__legend-item--event {
		color: var(--green-main);
	}

	.calendar__legend-item--checkpoint {
		color: var(--indigo-main);
	}

	.calendar__legend-item--session {
		color: var(--text-muted);
	}

	.calendar__legend-item--exam {
		color: var(--red-main);
	}

	.calendar__content {
		margin-top: 1rem;
	}

	.calendar__row {
		display: grid;
		grid-template-columns: 140px 1fr;
		gap: 0.5rem;
		border-bottom: 1px solid var(--border-main);
		padding: 0.75rem 0;
		align-items: center;
	}

	.calendar__row--today {
		background-color: var(--indigo-light);
	}

	.calendar__row--weekend {
		background-color: var(--border-muted);
	}

	.calendar__date {
		display: flex;
		flex-direction: column;
		font-size: 0.875rem;
		font-weight: 500;
		color: var(--text-main);
		white-space: nowrap;
	}

	.calendar__day-name {
		font-weight: 500;
	}

	.calendar__date-value {
		font-family: monospace;
		font-size: 0.875rem;
	}

	.calendar__row--today .calendar__date {
		font-weight: 700;
		color: var(--indigo-main);
	}

	.calendar__row--weekend .calendar__date {
		color: var(--red-main);
	}

	.calendar__columns {
		display: grid;
		grid-template-columns: repeat(4, 1fr);
		gap: 0.5rem;
	}

	.calendar__column {
		background-color: var(--bg-panel);
		border: 1px solid var(--border-main);
		border-radius: 0.375rem;
		padding: 0.5rem;
		font-size: 0.75rem;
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

	.calendar__list-item--session {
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

	.calendar__loading,
	.calendar__done {
		text-align: center;
		color: var(--text-muted);
		font-size: 0.875rem;
		padding: 1rem;
	}

	.calendar__load-more {
		width: 100%;
		padding: 0.75rem;
		background-color: var(--indigo-main);
		color: white;
		border: none;
		border-radius: 0.375rem;
		font-size: 0.875rem;
		font-weight: 500;
		cursor: pointer;
		text-align: center;
	}

	.calendar__load-more:hover {
		background-color: var(--indigo-hover);
	}
</style>
