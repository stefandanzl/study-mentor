<script lang="ts">
	import dayjs from 'dayjs';
	import { onMount } from 'svelte';
	import { pb } from '$lib/pocketbase';

	let rows = $state<any[]>([]);
	let loading = $state(false);
	let error = $state<string | undefined>(undefined);
	let selectedMonth = $state(dayjs().format('YYYY-MM'));

	onMount(async () => {
		await loadMonth();
	});

	async function loadMonth() {
		if (loading) return;
		loading = true;
		error = undefined;
		rows = [];

		const startDate = dayjs(selectedMonth + '-01').startOf('month').format('YYYY-MM-DD');
		const endDate = dayjs(selectedMonth + '-01').endOf('month').format('YYYY-MM-DD');

		try {
			const calendar = await pb.collection('calendar').getFullList({
				filter: `deleted = false && date_value >= '${startDate}' && date_value <= '${endDate}'`,
			});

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

			const eventsByDate = groupByDate(events, 'start_date');
			const checkpointsByDate = groupByDate(checkpoints, 'datum');
			const slotsByDate = groupByDate(slots, 'datum');
			const examsByDate = groupByDate(exams, 'start_date');

			for (const cal of calendar) {
				const dv = cal.date_value;
				const d = dayjs(dv);
				rows.push({
					date: dv,
					dayName: d.format('ddd'),
					isToday: dv === dayjs().format('YYYY-MM-DD'),
					events: eventsByDate[dv] || [],
					checkpoints: checkpointsByDate[dv] || [],
					slots: slotsByDate[dv] || [],
					exams: examsByDate[dv] || [],
				});
			}
		} catch (e: any) {
			console.error('[calendar/month] FAILED:', e.response?.message || e.message || e);
			error = e.response?.message || e.message || 'Failed to load month';
		} finally {
			loading = false;
		}
	}

	function groupByDate(records: any[], dateField: string): Record<string, any[]> {
		const grouped: Record<string, any[]> = {};
		for (const r of records) {
			const d = String(r[dateField]).slice(0, 10);
			if (!grouped[d]) grouped[d] = [];
			grouped[d].push(r);
		}
		return grouped;
	}
</script>

<div class="calendar">
	<div class="calendar__header">
		<h1 class="calendar__heading">Month View</h1>
		<input
			type="month"
			class="calendar__month-input"
			bind:value={selectedMonth}
			onchange={loadMonth}
		/>
	</div>

	{#if error}<p class="calendar__error">{error}</p>{/if}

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
			{#each rows as row}
				<tr class="calendar__row" class:calendar__row--today={row.isToday}>
					<td class="calendar__cell calendar__cell--date">
						<span class="calendar__day-name">{row.dayName}</span>
						<span class="calendar__date-value">{row.date}</span>
					</td>
					<td class="calendar__cell calendar__cell--event">
						{#if row.events.length > 0}
							<ul class="calendar__list">
								{#each row.events as e}
									<li class="calendar__list-item calendar__list-item--event">{e.title}</li>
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
</div>

<style>
	.calendar {
		max-width: 72rem;
		margin: 0 auto;
		padding: 1.5rem;
	}

	.calendar__header {
		display: flex;
		align-items: center;
		gap: 1rem;
		margin-bottom: 1rem;
	}

	.calendar__heading {
		font-size: 1.5rem;
		font-weight: 500;
		color: var(--text-main);
		margin: 0;
	}

	.calendar__month-input {
		padding: 0.5rem 0.75rem;
		background-color: var(--bg-input);
		border: 1px solid var(--border-main);
		border-radius: 0.375rem;
		color: var(--text-main);
		font-size: 0.875rem;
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
</style>