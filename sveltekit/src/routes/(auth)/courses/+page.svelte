<script lang="ts">
	import { onMount } from 'svelte';
	import { pb } from '$lib/pocketbase';
	import InputField from '$lib/components/InputField.svelte';
	import type { RecordModel } from 'pocketbase';

	type Course = RecordModel & {
		name: string;
		title: string;
		curriculum?: string;
		institute: string;
		professors: string;
		code: string;
		number: string;
		type: string;
		ects: number;
		sws: number;
		difficulty_rating: number;
		status: string;
		semester_number: number;
		semester_season: string;
		url: string;
		deleted: boolean;
		source: string;
	};

	let courses = $state<Course[]>([]);
	let pending = $state(false);
	let error = $state<string | undefined>(undefined);

	let name = $state('');
	let title = $state('');
	let curriculum = $state('');
	let institute = $state('');
	let professors = $state('');
	let code = $state('');
	let number = $state('');
	let type = $state('VO');
	let ects = $state('');
	let sws = $state('');
	let difficulty = $state('');
	let status = $state('planning');
	let semester = $state('');
	let season = $state('SS');
	let url = $state('');

	const types = ['VO', 'UE', 'VU', 'KU', 'LU', 'PR'];
	const statuses = ['done', 'failed', 'planning', 'preparing', 'dropped'];
	const seasons = ['SS', 'WS'];

	async function loadCourses() {
		courses = (await pb.collection('course').getFullList({
			sort: '-created',
			expand: 'curriculum',
		})) as Course[];
	}

	async function createCourse(e: SubmitEvent) {
		e.preventDefault();
		pending = true;
		error = undefined;
		try {
			await pb.collection('course').create({
				name,
				title,
				curriculum,
				institute,
				professors,
				code,
				number,
				type,
				ects: parseFloat(ects || '0'),
				sws: parseFloat(sws || '0'),
				difficulty_rating: parseInt(difficulty || '0', 10),
				status,
				semester_number: parseInt(semester || '0', 10),
				semester_season: season,
				url,
			});
			name = title = curriculum = institute = professors = code = number = ects = sws = difficulty = semester = url = '';
			status = 'planning';
			season = 'SS';
			await loadCourses();
		} catch (e: any) {
			error = e.response?.message || e.message || 'Failed to create course';
		} finally {
			pending = false;
		}
	}

	async function deleteCourse(id: string) {
		if (!confirm('Delete this course?')) return;
		try {
			await pb.collection('course').delete(id);
			await loadCourses();
		} catch (e: any) {
			error = e.response?.message || e.message || 'Failed to delete';
		}
	}

	async function softDeleteCourse(id: string) {
		try {
			await pb.collection('course').update(id, { deleted: true, source: 'user' });
			await loadCourses();
		} catch (e: any) {
			error = e.response?.message || e.message || 'Failed to mark deleted';
		}
	}

	onMount(() => {
		loadCourses();
	});
</script>

<div class="max-w-4xl mx-auto p-6 space-y-8">
	<h1 class="text-2xl font-bold text-gray-900">Courses</h1>

	<div class="bg-white p-6 rounded-lg shadow-md space-y-6">
		<h2 class="text-lg font-semibold text-gray-900">Add Course</h2>
		<form onsubmit={createCourse} class="grid grid-cols-1 md:grid-cols-2 gap-4">
			<InputField title="Name" name="name" type="text" value={name} oninput={(v) => name = v} />
			<InputField title="Title" name="title" type="text" value={title} oninput={(v) => title = v} />
			<InputField title="Curriculum ID" name="curriculum" type="text" value={curriculum} oninput={(v) => curriculum = v} />
			<InputField title="Institute" name="institute" type="text" value={institute} oninput={(v) => institute = v} />
			<InputField title="Professors" name="professors" type="text" value={professors} oninput={(v) => professors = v} />
			<InputField title="Code" name="code" type="text" value={code} oninput={(v) => code = v} />
			<InputField title="Number" name="number" type="text" value={number} oninput={(v) => number = v} />
			<label class="block text-sm font-medium text-gray-700">Type</label>
			<select
				name="type"
				bind:value={type}
				class="mt-1 block w-full rounded-md border-gray-300 shadow-sm focus:border-indigo-500 focus:ring-indigo-500"
			>
				{#each types as t}
					<option value={t}>{t}</option>
				{/each}
			</select>
			<InputField title="ECTS" name="ects" type="text" value={ects} oninput={(v) => ects = v} />
			<InputField title="SWS" name="sws" type="text" value={sws} oninput={(v) => sws = v} />
			<InputField title="Difficulty (1-5)" name="difficulty" type="text" value={difficulty} oninput={(v) => difficulty = v} />
			<label class="block text-sm font-medium text-gray-700">Status</label>
			<select
				name="status"
				bind:value={status}
				class="mt-1 block w-full rounded-md border-gray-300 shadow-sm focus:border-indigo-500 focus:ring-indigo-500"
			>
				{#each statuses as s}
					<option value={s}>{s}</option>
				{/each}
			</select>
			<InputField title="Semester Number" name="semester" type="text" value={semester} oninput={(v) => semester = v} />
			<label class="block text-sm font-medium text-gray-700">Season</label>
			<select name="season" bind:value={season} class="mt-1 block w-full rounded-md border-gray-300 shadow-sm focus:border-indigo-500 focus:ring-indigo-500">
				{#each seasons as ss}
					<option value={ss}>{ss}</option>
				{/each}
			</select>
			<InputField title="URL" name="url" type="text" value={url} oninput={(v) => url = v} />
			<button type="submit" class="col-span-full">{#if pending}Creating...{/if}</button>
			{#if error}<p class="text-red-500">{error}</p>{/if}
		</form>
	</div>

	<div class="bg-white p-6 rounded-lg shadow-md overflow-x-auto">
		<h2 class="text-lg font-semibold text-gray-900 mb-4">All Courses</h2>
		<table class="min-w-full divide-y divide-gray-200">
			<thead class="bg-gray-50">
				<tr>
					<th class="px-4 py-2 text-left text-sm font-medium text-gray-600">Name</th>
					<th class="px-4 py-2 text-left text-sm font-medium text-gray-600">Title</th>
					<th class="px-4 py-2 text-left text-sm font-medium text-gray-600">Code</th>
					<th class="px-4 py-2 text-left text-sm font-medium text-gray-600">ECTS</th>
					<th class="px-4 py-2 text-left text-sm font-medium text-gray-600">Status</th>
					<th class="px-4 py-2 text-left text-sm font-medium text-gray-600">Type</th>
					<th class="px-4 py-2 text-right text-sm font-medium text-gray-600">Actions</th>
				</tr>
			</thead>
			<tbody class="divide-y divide-gray-200">
				{#each courses as c (c.id)}
					<tr class="hover:bg-gray-50">
						<td class="px-4 py-2 text-sm text-gray-900">{c.name}</td>
						<td class="px-4 py-2 text-sm text-gray-900">{c.title}</td>
						<td class="px-4 py-2 text-sm text-gray-600">{c.code}</td>
						<td class="px-4 py-2 text-sm text-gray-600">{c.ects}</td>
						<td class="px-4 py-2 text-sm text-gray-600">{c.status}</td>
						<td class="px-4 py-2 text-sm text-gray-600">{c.type}</td>
						<td class="px-4 py-2 text-right text-sm">
							<button
								onclick={() => softDeleteCourse(c.id)}
								class="text-red-600 hover:text-red-800 text-xs underline"
							>
								Soft delete
							</button>
							<button
								onclick={() => deleteCourse(c.id)}
								class="ml-2 text-red-600 hover:text-red-800 text-xs underline"
							>
								Hard delete
							</button>
						</td>
					</tr>
				{/each}
			</tbody>
		</table>
		{#if courses.length === 0}
			<p class="text-center text-gray-500 mt-4">No courses yet. Add one above.</p>
		{/if}
	</div>
</div>