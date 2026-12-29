<script lang="ts">
	import { authState, logout } from '$lib/auth.svelte';
	import { goto } from '$app/navigation';

	let { children } = $props();
</script>

<nav class="flex items-center justify-between bg-white px-4 py-2 shadow border-b">
	<div class="flex items-center gap-4">
		<a
			href="/"
			onclick={() => goto('/')}
			class="flex items-center gap-2 font-semibold text-gray-900 hover:text-indigo-600"
		>
			<span class="text-lg">📚</span> <span>Study Mentor</span>
		</a>
	</div>
	<div class="flex items-center gap-3">
		<a
			href="/courses"
			onclick={() => goto('/courses')}
			class="px-3 py-1.5 rounded text-sm font-medium text-indigo-600 bg-indigo-50 hover:bg-indigo-100"
		>
			Courses
		</a>
		<a
			href="/exam_dates"
			onclick={() => goto('/exam_dates')}
			class="px-3 py-1.5 rounded text-sm font-medium text-indigo-600 bg-indigo-50 hover:bg-indigo-100"
		>
			Exam Dates
		</a>
		<div class="hidden sm:flex items-center gap-2 text-sm text-gray-600">
			<span>{authState.user?.email}</span>
		</div>
		<button
			class="rounded bg-gray-600 px-3 py-1.5 text-sm text-white hover:bg-gray-700"
			onclick={logout}
		>
			Logout
		</button>
	</div>
</nav>

<div class="max-w-6xl mx-auto p-4 space-y-4">
	{@render children?.()}
</div>
