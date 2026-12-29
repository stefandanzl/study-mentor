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

	const statCards = $derived([
		{
			label: 'Courses',
			value: String(coursesCount),
			icon: '📚',
			href: '/courses',
			color: 'bg-indigo-600',
		},
		{
			label: 'Upcoming Exams',
			value: String(examsCount),
			icon: '📅',
			href: '/exam_dates',
			color: 'bg-indigo-600',
		},
		{
			label: 'Preparations',
			value: String(prepsCount),
			icon: '📖',
			href: '/preparations',
			color: 'bg-indigo-600',
		},
	]);
</script>

<div class="max-w-6xl mx-auto p-6 space-y-8">
	<div class="bg-white p-6 rounded-lg shadow-md">
		<h1 class="text-3xl font-bold text-gray-900 mb-2">Dashboard</h1>
		<p class="text-gray-600">
			Welcome back, {authState.user?.email || ''}! Here's your study overview.
		</p>
	</div>

	<div class="grid grid-cols-1 md:grid-cols-3 gap-6">
		{#each statCards as stat (stat.label)}
			<a
				href={stat.href}
				class="bg-white p-6 rounded-lg shadow-md hover:shadow-lg transition-shadow flex items-center justify-between group"
			>
				<div>
					<p class="text-sm font-medium text-gray-500 uppercase tracking-wider">{stat.label}</p>
					<p class="text-3xl font-bold text-gray-900 mt-1">{stat.value}</p>
				</div>
				<div class="w-12 h-12 rounded-full {stat.color} flex items-center justify-center text-white group-hover:opacity-90 transition-opacity">
					{stat.icon}
				</div>
			</a>
		{/each}
	</div>

	{#if loading}
		<div class="text-center py-8 text-gray-500">Loading...</div>
	{:else}
		<div class="grid grid-cols-1 lg:grid-cols-3 gap-6">
			<div class="lg:col-span-2 bg-white p-6 rounded-lg shadow-md">
				<h2 class="text-xl font-semibold text-gray-900 mb-4">Quick Actions</h2>
				<div class="grid grid-cols-2 gap-4">
					<a
						href="/courses"
						class="bg-white p-4 rounded-lg shadow-sm border border-gray-200 hover:bg-gray-50 hover:border-indigo-200 transition-all"
					>
						<div class="text-2xl mb-2">📚</div>
						<p class="font-medium text-gray-900">Manage Courses</p>
						<p class="text-sm text-gray-500 mt-1">Add, edit, and track your courses</p>
					</a>
					<a
						href="/exam_dates"
						class="bg-white p-4 rounded-lg shadow-sm border border-gray-200 hover:bg-gray-50 hover:border-indigo-200 transition-all"
					>
						<div class="text-2xl mb-2">📅</div>
						<p class="font-medium text-gray-900">Exam Dates</p>
						<p class="text-sm text-gray-500 mt-1">Track upcoming exam schedules</p>
					</a>
					<a
						href="/preparations"
						class="bg-white p-4 rounded-lg shadow-sm border border-gray-200 hover:bg-gray-50 hover:border-indigo-200 transition-all"
					>
						<div class="text-2xl mb-2">📖</div>
						<p class="font-medium text-gray-900">Preparations</p>
						<p class="text-sm text-gray-500 mt-1">Plan your study workload</p>
					</a>
					<a
						href="/calendar"
						class="bg-white p-4 rounded-lg shadow-sm border border-gray-200 hover:bg-gray-50 hover:border-indigo-200 transition-all"
					>
						<div class="text-2xl mb-2">🗓️</div>
						<p class="font-medium text-gray-900">Calendar</p>
						<p class="text-sm text-gray-500 mt-1">View your schedule (coming soon)</p>
					</a>
				</div>
			</div>

			<div class="bg-white p-6 rounded-lg shadow-md">
				<h2 class="text-xl font-semibold text-gray-900 mb-4">Sections</h2>
				<nav class="space-y-3">
					<a
						href="/courses"
						class="block p-3 rounded-lg text-indigo-600 hover:bg-indigo-50 hover:text-indigo-800"
						>📚 Courses</a
					>
					<a
						href="/exam_dates"
						class="block p-3 rounded-lg text-indigo-600 hover:bg-indigo-50 hover:text-indigo-800"
						>📅 Exam Dates</a
					>
					<a
						href="/preparations"
						class="block p-3 rounded-lg text-indigo-600 hover:bg-indigo-50 hover:text-indigo-800"
						>📖 Preparations</a
					>
					<a
						href="/calendar"
						class="block p-3 rounded-lg text-indigo-600 hover:bg-indigo-50 hover:text-indigo-800"
						>🗓️ Calendar View</a
					>
				</nav>
			</div>
		</div>
	{/if}
</div>