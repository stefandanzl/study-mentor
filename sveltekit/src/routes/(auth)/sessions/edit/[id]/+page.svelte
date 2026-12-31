<script lang="ts">
	import { page } from '$app/state';
	import { onMount } from 'svelte';

	import { goto } from '$app/navigation';
	import { pb } from '$lib/pocketbase';
	import SessionMask from '$lib/components/SessionMask.svelte';
	import { toDateTimeLocalInput, toIsoFromLocal } from '$lib/utils';

	let chapters: any[] = $state([]);
	let session: any = $state(null);
	let loading = $state(false);
	let error = $state<string | undefined>(undefined);

	const id = $derived(page.params.id);
	const isNew = $derived(!id);

	onMount(async () => {
		await loadChapters();
		if (!isNew) await loadSession();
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

	async function loadSession() {
		if (!id) return;
		loading = true;
		error = undefined;
		try {
			session = await pb.collection('session').getOne(id, {
				expand: 'chapter',
			});
		} catch (e: any) {
			error = e.response?.message || e.message || 'Failed to load session';
		} finally {
			loading = false;
		}
	}

	async function handleSubmit(mode: 'log' | 'plan' | 'edit', data: Record<string, any>) {
		loading = true;
		error = undefined;
		try {
			if (isNew) {
				await pb.collection('session').create({
					chapter: data.chapter,
					start_date: toIsoFromLocal(data.start_date),
					end_date: toIsoFromLocal(data.end_date),
					hours: data.hours,
					note: data.note ?? '',
					rating: data.rating ?? undefined,
					work_type: data.work_type,
				});
			} else {
				await pb.collection('session').update(id!, {
					chapter: data.chapter,
					start_date: toIsoFromLocal(data.start_date),
					end_date: toIsoFromLocal(data.end_date),
					hours: data.hours,
					note: data.note ?? '',
					rating: data.rating ?? undefined,
					work_type: data.work_type,
				});
			}
			goto('/sessions');
		} catch (e: any) {
			error = e.response?.message || e.message || 'Failed to save session';
		} finally {
			loading = false;
		}
	}

	async function handleDelete(id: string) {
		if (!confirm('Delete this session?')) return;
		try {
			await pb.collection('session').update(id, { deleted: true, source: 'user' });
			goto('/sessions');
		} catch (e: any) {
			error = e.response?.message || e.message || 'Failed to delete session';
		}
	}

	function handleCancel() {
		goto('/sessions');
	}
</script>

<div class="session-page">
	{#if isNew}
		<h2 class="session-page__title">New session</h2>
	{:else if session}
		<h2 class="session-page__title">Edit session</h2>
	{/if}

	{#if session || isNew}
		<SessionMask
			mode="edit"
			{chapters}
			session={session}
			onSubmit={(mode, data) => handleSubmit(mode, data)}
			onDelete={handleDelete}
			onCancel={handleCancel}
		/>
	{:else if error}
		<p class="session-page__error">{error}</p>
	{:else}
		<p class="session-page__loading">Loading session…</p>
	{/if}
</div>

<style>
	.session-page {
		max-width: 72rem;
		margin: 0 auto;
		padding: 1.5rem;
	}

	.session-page__title {
		font-size: 1.125rem;
		font-weight: 600;
		color: var(--text-main);
		margin-bottom: 1rem;
	}

	.session-page__error {
		color: var(--red-main);
		font-size: 0.875rem;
	}

	.session-page__loading {
		color: var(--text-muted);
		font-size: 0.875rem;
	}
</style>