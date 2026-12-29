<script lang="ts">
	import dayjs from 'dayjs';
	import { onMount } from 'svelte';
	import { pb } from '$lib/pocketbase';

	let weeks = $state<any[]>([]);
	let loading = $state(false);
	let error = $state<string | undefined>(undefined);

	// Determine the start of the current (or upcoming) semester:
	// WS starts ~Oct 1, SS starts ~Mar 1
	function semesterStart(now = dayjs()): dayjs.Dayjs {
		const m = now.month() + 1; // 1-12
		if (m >= 10 || m === 1) {
			// winter semester (Oct - Jan)
			return m >= 10 ? dayjs(now.year() + '-10-01') : dayjs(now.year() - 1 + '-10-01');
		}
		if (m >= 3) {
			// summer semester (Mar - Jul)
			return dayjs(now.year() + '-03-01');
		}
		// Feb: upcoming summer semester
		return dayjs(now.year() + '-03-01');
	}

	onMount(async () => {
		await loadSemester();
	});

	async function loadSemester() {
		if (loading) return;
		loading = true;
		error = undefined;
		weeks = [];

		const start = semesterStart();
		const end = start.add(15, 'week');

		try {
			const calendar = await pb.collection('calendar').getFullList({
				filter: `deleted = false && date_value >= '${start.format('YYYY-MM-DD')}' && date_value <= '${end.format('YYYY-MM-DD')}'`,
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

			// all calendar days in the 15-week range
			const byDate: Record<string, any> = {};
			for (const cal of calendar) {
				const dv = cal.date_value;
				byDate[dv] = {
					date: dv,
					events: eventsByDate[dv] || [],
					checkpoints: checkpointsByDate[dv] || [],
					slots: slotsByDate[dv] || [],
					exams: examsByDate[dv] || [],
				};
			}

			for (let w = 0; w < 15; w++) {
				const weekStart = start.add(w, 'week');
				const days: any[] = [];
				for (let d = 0; d < 7; d++) {
					const dv = weekStart.add(d, 'day').format('YYYY-MM-DD');
					days.push(byDate[dv] || { date: dv, events: [], checkpoints: [], slots: [], exams: [] });
				}
				weeks.push({
					index: w + 1,
					start: weekStart.format('YYYY-MM-DD'),
					end: weekStart.add(6, 'day').format('YYYY-MM-DD'),
					days,
				});
			}
		} catch (e: any) {
			console.error('[calendar/semester] FAILED:', e.response?.message || e.message || e);
			error = e.response?.message || e.message || 'Failed to load semester';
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
	<h1 class="calendar__heading">Semester View</h1>

	{#if error}<p class="calendar__error">{error}</p>{/if}

	<div class="semester">
		{#each weeks as week}
			<div class="semester__week">
				<div class="semester__week-header">
					Week {week.index} <span class="semester__week-dates">{week.start} – {week.end}</span>
				</div>
				<div class="semester__days">
					{#each week.days as day}
						<div class="semester__day" class:semester__day--today={day.date === dayjs().format('YYYY-MM-DD')}>
							<div class="semester__day-date">{day.date}</div>
							{#if day.events.length > 0}
								<div class="semester__day-events">
									{#each day.events as e}
										<div class="semester__event">{e.title}</div>
									{/each}
								</div>
							{/if}
							{#if day.exams.length > 0}
								<div class="semester__exams">
									{#each day.exams as x}
										<div class="semester__exam">{x.title || x.details}</div>
									{/each}
								</div>
							{/if}
						</div>
					{/each}
				</div>
			</div>
		{/each}
	</div>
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

	.semester {
		display: flex;
		flex-direction: column;
		gap: 0.75rem;
	}

	.semester__week {
		background-color: var(--bg-panel);
		border: 1px solid var(--border-main);
		border-radius: 0.5rem;
		overflow: hidden;
	}

	.semester__week-header {
		padding: 0.5rem 0.75rem;
		font-size: 0.75rem;
		font-weight: 600;
		color: var(--text-muted);
		background-color: var(--bg-panel-hover);
		border-bottom: 1px solid var(--border-main);
	}

	.semester__week-dates {
		font-weight: 400;
		margin-left: 0.5rem;
	}

	.semester__days {
		display: grid;
		grid-template-columns: repeat(7, 1fr);
	}

	.semester__day {
		padding: 0.5rem;
		min-height: 4rem;
		border-right: 1px solid var(--border-main);
		font-size: 0.75rem;
		color: var(--text-main);
	}

	.semester__day:last-child {
		border-right: none;
	}

	.semester__day--today {
		background-color: var(--indigo-light);
	}

	.semester__day-date {
		font-family: monospace;
		color: var(--text-muted);
		margin-bottom: 0.25rem;
	}

	.semester__event {
		color: var(--green-main);
	}

	.semester__exam {
		color: var(--red-main);
	}
</style>