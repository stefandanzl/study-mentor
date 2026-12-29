<script lang="ts">
	import { onMount } from 'svelte';
	import { pb } from '$lib/pocketbase';
	import InputField from '$lib/components/InputField.svelte';
	import SubmitButton from '$lib/components/SubmitButton.svelte';
	import { goto } from '$app/navigation';
	import type { RecordModel } from 'pocketbase';

	type Course = RecordModel & {
		title: string;
	};

	type ExamDate = RecordModel & {
		course: Course;
		start_date: string;
		end_date: string;
		register_before?: string;
		drop_before?: string;
		location: string;
		details: string;
		deleted: boolean;
		source: string;
	};

	let examDates = $state<ExamDate[]>([]);
	let pending = $state(false);
	let error = $state<string | undefined>(undefined);

	let courseId = $state('');
	let start = $state('');
	let end = $state('');
	let register = $state('');
	let drop = $state('');
	let location = $state('');
	let details = $state('');

	const types = ['VO', 'UE', 'VU', 'KU', 'LU', 'PR'];

	onMount(async () => {
		try {
			examDates = (await pb.collection('exam_date').getFullList({
				sort: '-created',
				expand: 'course',
			})) as ExamDate[];
		} catch (e) {
			console.error('Failed to load exam dates:', e);
		}
	});

	async function createExamDate(e: SubmitEvent) {
		e.preventDefault();
		pending = true;
		error = undefined;
		try {
			await pb.collection('exam_date').create({
				course: courseId,
				start_date: start,
				end_date: end,
				register_before: register || undefined,
				drop_before: drop || undefined,
				location,
				details,
			});
			courseId = start = end = register = drop = location = details = '';
			pending = false;
			await pb.collection('exam_date').getList(1, 1, {
				sort: '-created',
				expand: 'course',
			});
		} catch (e: any) {
			error = e.response?.message || e.message || 'Failed to create exam date';
		} finally {
			pending = false;
		}
	}

	async function softDelete(id: string) {
		try {
			await pb.collection('exam_date').update(id, { deleted: true, source: 'user' });
			examDates = (await pb.collection('exam_date').getFullList({
				sort: '-created',
				expand: 'course',
			})) as ExamDate[];
		} catch (e: any) {
			error = e.response?.message || e.message || 'Failed to mark deleted';
		}
	}
</script>

<div class="max-w-4xl mx-auto p-6 space-y-8">
	<h1 class="text-2xl font-bold text-gray-900">Exam Dates</h1>

	<div class="bg-white p-6 rounded-lg shadow-md space-y-6">
		<h2 class="text-lg font-semibold text-gray-900">Add Exam Date</h2>
		<form onsubmit={createExamDate} class="grid grid-cols-1 md:grid-cols-3 gap-4">
			<label class="block text-sm font-medium text-gray-700">Course</label>
			<select
				class="mt-1 block w-full rounded-md border-gray-300 shadow-sm focus:border-indigo-500 focus:ring-indigo-500"
			>
				<option value="">Select a course...</option>
				{#each examDates as ed}
					<option value={ed.course.id}>{ed.course.title || ed.course.id}</option>
				{/each}
			</select>
			<InputField title="Start date" name="start" type="date" value={start} oninput={(v) => start = v} />
			<InputField title="End date" name="end" type="date" value={end} oninput={(v) => end = v} />
			<InputField title="Register before" name="register" type="date" value={register} oninput={(v) => register = v} />
			<InputField title="Drop before" name="drop" type="date" value={drop} oninput={(v) => drop = v} />
			<InputField title="Location" name="location" type="text" value={location} oninput={(v) => location = v} />
			<InputField title="Details" name="details" type="text" value={details} oninput={(v) => details = v} />
			<button type="submit" class="col-span-3">{#if pending}Creating...{/if}</button>
			{#if error}<p class="text-red-500">{error}</p>{/if}
		</form>
	</div>

	<div class="bg-white p-6 rounded-lg shadow-md overflow-x-auto">
		<h2 class="text-lg font-semibold text-gray-900 mb-4">All Exam Dates</h2>
		<table class="min-w-full divide-y divide-gray-200">
			<thead class="bg-gray-50">
				<tr>
					<th class="px-4 py-2 text-left text-sm font-medium text-gray-600">Course</th>
					<th class="px-4 py-2 text-left text-sm font-medium text-gray-600">Start</th>
					<th class="px-4 py-2 text-left text-sm font-medium text-gray-600">End</th>
					<th class="px-4 py-2 text-left text-sm font-medium text-gray-600">Register</th>
					<th class="px-4 py-2 text-left text-sm font-medium text-gray-600">Drop</th>
					<th class="px-4 py-2 text-left text-sm font-medium text-gray-600">Location</th>
					<th class="px-4 py-2 text-left text-sm font-medium text-gray-600">Details</th>
					<th class="px-4 py-2 text-right text-sm font-medium text-gray-600">Actions</th>
				</tr>
			</thead>
			<tbody class="divide-y divide-gray-200">
				{#each examDates as ed (ed.id)}
					<tr class="hover:bg-gray-50">
						<td class="px-4 py-2 text-sm text-gray-900">
							{ed.course?.title || ed.course?.id || '-'}
						</td>
						<td class="px-4 py-2 text-sm text-gray-600">{ed.start_date}</td>
						<td class="px-4 py-2 text-sm text-gray-600">{ed.end_date}</td>
						<td class="px-4 py-2 text-sm text-gray-600">{ed.register_before || '-'}</td>
						<td class="px-4 py-2 text-sm text-gray-600">{ed.drop_before || '-'}</td>
						<td class="px-4 py-2 text-sm text-gray-600">{ed.location}</td>
						<td class="px-4 py-2 text-sm text-gray-600">{ed.details}</td>
						<td class="px-4 py-2 text-right text-sm">
							<button
								onclick={() => softDelete(ed.id)}
								class="text-red-600 hover:text-red-800 text-xs underline"
							>
								Soft delete
							</button>
						</td>
					</tr>
				{/each}
			</tbody>
		</table>
		{#if examDates.length === 0}
			<p class="text-center text-gray-500 mt-4">No exam dates yet. Add one above.</p>
		{/if}
	</div>
</div>