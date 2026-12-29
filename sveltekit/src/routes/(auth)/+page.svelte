<script lang="ts">
import { onMount } from 'svelte';
import { pb } from '$lib/pocketbase';
import { authState } from '$lib/auth.svelte';

let coursesCount = $state(0);
let examsCount = $state(0);
let prepsCount = $state(0);
let loading = $state(true);

onMount(async () => {
	try {
		const [courses, exams, preps] = await Promise.all([
			pb.collection('course').getFullList({ filter: 'deleted = false' }),
			pb.collection('exam_date').getFullList({ filter: 'deleted = false' }),
			pb.collection('preparation').getFullList({ filter: 'deleted = false' }),
		]);
		coursesCount = courses.length;
		examsCount = exams.length;
		prepsCount = preps.length;
	} catch (e) {
		console.error('Failed to load stats:', e);
	} finally {
		loading = false;
	}
});
</script>

<div class="dashboard">
	<div class="dashboard__header">
		<h1 class="dashboard__title">Dashboard</h1>
		<p class="dashboard__subtitle">
			Welcome back, {authState.user?.email || ''}! Here's your study overview.
		</p>
	</div>

	<div class="dashboard__stats">
		<div class="dashboard__stat">
			<div class="dashboard__stat-label">Courses</div>
			<div class="dashboard__stat-value">{coursesCount}</div>
		</div>
		<div class="dashboard__stat">
			<div class="dashboard__stat-label">Exams</div>
			<div class="dashboard__stat-value">{examsCount}</div>
		</div>
		<div class="dashboard__stat">
			<div class="dashboard__stat-label">Preparations</div>
			<div class="dashboard__stat-value">{prepsCount}</div>
		</div>
	</div>
</div>

<style>
.dashboard {
	max-width: 72rem;
	margin: 0 auto;
	padding: 1.5rem;
	background-color: var(--bg-body);
	color: var(--text-main);
}
.dashboard__header {
	margin-bottom: 2rem;
}
.dashboard__title {
	font-size: 2rem;
	font-weight: 600;
	color: var(--text-main);
	margin-bottom: 0.5rem;
}
.dashboard__subtitle {
	color: var(--text-muted);
	font-size: 0.875rem;
}
.dashboard__stats {
	display: flex;
	gap: 1rem;
}
.dashboard__stat {
	background-color: var(--bg-panel);
	border: 1px solid var(--border-main);
	border-radius: 0.5rem;
	padding: 1rem;
	flex: 1;
}
.dashboard__stat-label {
	font-size: 0.75rem;
	font-weight: 500;
	color: var(--text-muted);
	text-transform: uppercase;
	letter-spacing: 0.05em;
	margin-bottom: 0.5rem;
}
.dashboard__stat-value {
	font-size: 2rem;
	font-weight: 700;
	color: var(--text-main);
}
</style>