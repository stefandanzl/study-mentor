<script lang="ts">
	import { onMount } from 'svelte';

	import { goto } from '$app/navigation';
	import { pb } from '$lib/pocketbase';
	import SessionMask from '$lib/components/SessionMask.svelte';
	import { toIsoFromLocal } from '$lib/utils';

	let chapters: any[] = $state([]);
	let loading = $state(false);
	let error = $state<string | undefined>(undefined);

	onMount(async () => {
		await loadChapters();
	});

	async function loadChapters() {
		try {
			chapters = await pb.collection('chapter').getFullList({
				filter: 'deleted = false',
				sort: 'course,index',
			});
		} catch (e: any) {
			error = e.response?.message || e.message || 'Failed to load chapters';
		}
	}

	async function handleSubmit(mode: 'edit' | 'log' | 'plan', data: Record<string, any>) {
		loading = true;
		error = undefined;
		try {
			await pb.collection('session').create({
				chapter: data.chapter,
				start_date: toIsoFromLocal(data.start_date),
				end_date: toIsoFromLocal(data.end_date),
				hours: data.hours,
				note: data.note ?? '',
				rating: data.rating ?? undefined,
				work_type: data.work_type,
			});
			goto('/sessions');
		} catch (e: any) {
			error = e.response?.message || e.message || 'Failed to create session';
		} finally {
			loading = false;
		}
	}

	function handleCancel() {
		goto('/sessions');
	}
</script>

<div class="session-page">
	<SessionMask
		mode="log"
		{chapters}
		onSubmit={(mode, data) => handleSubmit(mode, data)}
		onCancel={handleCancel}
	/>
</div>

<style>
	.session-page {
		max-width: 72rem;
		margin: 0 auto;
		padding: 1.5rem;
	}
</style>