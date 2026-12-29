<script lang="ts">
	import { onMount } from 'svelte';
	import { pb } from '$lib/pocketbase';
	import InputField from '$lib/components/InputField.svelte';
	import SubmitButton from '$lib/components/SubmitButton.svelte';
	import { goto } from '$app/navigation';

	let preparations = $state<any[]>([]);
	let pending = $state(false);
	let error = $state<string | undefined>(undefined);
	let result = $state<any>(null);

	let courseId = $state('');
	let examDate = $state('');
	let safetyFactor = $state('1.2');
	let hoursPerDay = $state('4');
	let daysPerWeek = $state('5');
	let status = $state('geplant');

	onMount(async () => {
		try {
			const data = await pb.collection('preparation').getFullList({
				sort: '-created',
				expand: 'course',
			});
			preparations = data;
		} catch (e) {
			console.error('Failed to load preparations:', e);
		}
	});

	async function createPreparation(e: SubmitEvent) {
		e.preventDefault();
		pending = true;
		error = undefined;
		result = null;
		try {
			await pb.collection('preparation').create({
				course: courseId,
				exam_date: examDate || undefined,
				safety_factor: parseFloat(safetyFactor || '1.2'),
				total_hours: 0,
				study_weeks: 0,
				hours_per_day: parseInt(hoursPerDay || '4', 10),
				days_per_week: parseInt(daysPerWeek || '5', 10),
				status,
			});
			courseId = examDate = '';
			safetyFactor = '1.2';
			hoursPerDay = '4';
			daysPerWeek = '5';
			status = 'geplant';
			await pb.collection('preparation').getList(1, 100, {
				sort: '-created',
				expand: 'course',
			});
		} catch (e: any) {
			error = e.response?.message || e.message || 'Failed to create preparation';
		} finally {
			pending = false;
		}
	}

	async function calcWorkload(id: string, ects: number, safety: number) {
		try {
			const res = await pb.send('/api/study/workload', {
				method: 'POST',
				body: JSON.stringify({ preparation: id, ects, safety_factor: safety }),
				headers: { 'Content-Type': 'application/json' },
			});
			result = res;
		} catch (e: any) {
			error = e.response?.message || e.message || 'Workload calculation failed';
		}
	}

	async function backwardPlan(id: string, examDate: string, ects: number, safety: number, hoursPerDay: number, daysPerWeek: number) {
		try {
			const res = await pb.send('/api/study/plan', {
				method: 'POST',
				body: JSON.stringify({
					preparation: id,
					exam_date: examDate,
					ects,
					safety_factor: safety,
					hours_per_day: hoursPerDay,
					days_per_week: daysPerWeek,
				}),
			});
			result = res;
		} catch (e: any) {
			error = e.response?.message || e.message || 'Backward planning failed';
		}
	}

	async function softDelete(id: string) {
		try {
			await pb.collection('preparation').update(id, { deleted: true, source: 'user' });
			await pb.collection('preparation').getList(1, 100, {
				sort: '-created',
				expand: 'course',
			});
		} catch (e: any) {
			error = e.response?.message || e.message || 'Failed to mark deleted';
		}
	}
</script>

<div class="max-w-6xl mx-auto p-6 space-y-8">
	<h1 class="text-2xl font-bold text-gray-900">Exam Preparation &amp; Workload</h1>

	<div class="bg-white p-6 rounded-lg shadow-md space-y-6">
		<h2 class="text-lg font-semibold text-gray-900">Add Preparation</h2>
		<form onsubmit={createPreparation} class="grid grid-cols-1 md:grid-cols-4 gap-4">
			<label class="block text-sm font-medium text-gray-700">Course</label>
			<select
				class="mt-1 block w-full rounded-md border-gray-300 shadow-sm focus:border-indigo-500 focus:ring-indigo-500"
			>
				<option value="">Select course...</option>
				{#each preparations as p}
					<option value={p.course}>{p.course || '—'}</option>
				{/each}
			</select>
			<InputField title="Exam date" name="examDate" type="date" value={examDate} oninput={(v) => examDate = v} />
			<InputField title="Safety factor" name="safetyFactor" type="text" value={safetyFactor} oninput={(v) => safetyFactor = v} />
			<InputField title="Hours/day" name="hoursPerDay" type="text" value={hoursPerDay} oninput={(v) => hoursPerDay = v} />
			<InputField title="Days/week" name="daysPerWeek" type="text" value={daysPerWeek} oninput={(v) => daysPerWeek = v} />
			<label class="block text-sm font-medium text-gray-700">Status</label>
			<select
				class="mt-1 block w-full rounded-md border-gray-300 shadow-sm focus:border-indigo-500 focus:ring-indigo-500"
			>
				<option value="geplant">Geplant</option>
				<option value="laufend">Laufend</option>
				<option value="bestanden">Bestanden</option>
				<option value="abgebrochen">Abgebrochen</option>
			</select>
			<button type="submit" class="col-span-full">{#if pending}Creating...{/if}</button>
			{#if error}<p class="text-red-500">{error}</p>{/if}
		</form>
	</div>

	<div class="bg-white p-6 rounded-lg shadow-md space-y-6">
		<h2 class="text-lg font-semibold text-gray-900">Workload Calculation</h2>
		<p class="text-sm text-gray-600">
			Formula: total_hours = ECTS × 25 (hours per ECTS) × safety_factor
		</p>
		<form
			onsubmit={(e) => {
				e.preventDefault();
				const formData = new FormData(e.currentTarget as HTMLFormElement);
				const id = formData.get('calcId') as string;
				const ects = parseFloat(formData.get('calcEcts') as string) || 0;
				const safety = parseFloat(formData.get('calcSafety') as string) || 1.2;
				calcWorkload(id, ects, safety);
			}}
			class="grid grid-cols-1 md:grid-cols-3 gap-4"
		>
			<InputField title="Preparation ID" name="calcId" type="text" />
			<InputField title="ECTS" name="calcEcts" type="text" />
			<InputField title="Safety factor" name="calcSafety" type="text" />
			<button type="submit" class="col-span-full">{#if pending}Calculating...{/if}</button>
		</form>
	</div>

	{#if result}
		<div class="bg-green-50 p-4 rounded-lg border border-green-200">
			<h3 class="text-sm font-semibold text-green-900 mb-2">Result</h3>
			<pre class="text-sm text-green-800">{JSON.stringify(result, null, 2)}</pre>
		</div>
	{/if}

	{#if error}<p class="text-red-500">{error}</p>{/if}
</div>

{#snippet prepTable()}
	<div class="bg-white p-6 rounded-lg shadow-md overflow-x-auto">
		<h2 class="text-lg font-semibold text-gray-900 mb-4">All Preparations</h2>
		<table class="min-w-full divide-y divide-gray-200">
			<thead class="bg-gray-50">
				<tr>
					<th class="px-4 py-2 text-left text-sm font-medium text-gray-600">Course</th>
					<th class="px-4 py-2 text-left text-sm font-medium text-gray-600">Exam date</th>
					<th class="px-4 py-2 text-left text-sm font-medium text-gray-600">Safety</th>
					<th class="px-4 py-2 text-left text-sm font-medium text-gray-600">Total hours</th>
					<th class="px-4 py-2 text-left text-sm font-medium text-gray-600">Study weeks</th>
					<th class="px-4 py-2 text-left text-sm font-medium text-gray-600">Start</th>
					<th class="px-4 py-2 text-left text-sm font-medium text-gray-600">Status</th>
					<th class="px-4 py-2 text-right text-sm font-medium text-gray-600">Actions</th>
				</tr>
			</thead>
			<tbody class="divide-y divide-gray-200">
				{#each preparations as p}
					<tr class="hover:bg-gray-50">
						<td class="px-4 py-2 text-sm text-gray-900">
							{p.course || '—'}
						</td>
						<td class="px-4 py-2 text-sm text-gray-600">{p.exam_date || '-'}</td>
						<td class="px-4 py-2 text-sm text-gray-600">{p.safety_factor}</td>
						<td class="px-4 py-2 text-sm text-gray-600">{p.total_hours}</td>
						<td class="px-4 py-2 text-sm text-gray-600">{p.study_weeks}</td>
						<td class="px-4 py-2 text-sm text-gray-600">{p.study_start || '-'}</td>
						<td class="px-4 py-2 text-sm text-gray-600">{p.status}</td>
						<td class="px-4 py-2 text-right text-sm">
							<button
								onclick={() => softDelete(p.id)}
								class="text-red-600 hover:text-red-800 text-xs underline"
							>
								Soft delete
							</button>
						</td>
					</tr>
				{/each}
			</tbody>
		</table>
		{#if preparations.length === 0}
			<p class="text-center text-gray-500 mt-4">No preparations yet. Add one above.</p>
		{/if}
	</div>
{/snippet}