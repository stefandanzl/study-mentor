<script lang="ts">
	import { onMount } from 'svelte';
	import { authState, logout } from '$lib/auth.svelte';
	import { goto } from '$app/navigation';

	let { children } = $props();

	let theme = $state<'system' | 'light' | 'dark'>('system');

	onMount(() => {
		const stored = localStorage.getItem('theme');
		if (stored === 'light' || stored === 'dark' || stored === 'system') {
			theme = stored;
		}
		applyTheme();

		const mq = window.matchMedia('(prefers-color-scheme: dark)');
		const onChange = () => {
			if (theme === 'system') applyTheme();
		};
		mq.addEventListener('change', onChange);
		return () => mq.removeEventListener('change', onChange);
	});

	function applyTheme() {
		const isDark =
			theme === 'dark' ||
			(theme === 'system' && window.matchMedia('(prefers-color-scheme: dark)').matches);
		document.documentElement.classList.toggle('dark', isDark);
	}

	function toggleTheme() {
		const order: Array<'system' | 'light' | 'dark'> = ['system', 'light', 'dark'];
		theme = order[(order.indexOf(theme) + 1) % order.length];
		localStorage.setItem('theme', theme);
		applyTheme();
	}
</script>

<div class="navbar">
	<div class="navbar__content">
		<div class="navbar__left">
			<a href="/" onclick={() => goto('/')} class="brand">
				<span class="brand__emoji">📚</span> <span>Study Mentor</span>
			</a>
		</div>
		<div class="navbar__right">
			<a href="/courses" onclick={() => goto('/courses')} class="nav-link">Courses</a>
			<a
				href="/exam_dates"
				onclick={() => goto('/exam_dates')}
				class="nav-link"
			>
				Exam Dates
			</a>
			<a href="/preparations" onclick={() => goto('/preparations')} class="nav-link">
				Preparations
			</a>
			<a href="/calendar" onclick={() => goto('/calendar')} class="nav-link">Calendar</a>
			<div class="user-email">{authState.user?.email}</div>
			<button class="theme-toggle" onclick={toggleTheme}>
				{theme === 'system' ? '🖥️' : theme === 'light' ? '☀️' : '🌙'}
			</button>
			<button class="logout-btn" onclick={logout}>Logout</button>
		</div>
	</div>
</div>

<div class="main">
	{@render children?.()}
</div>

<style>
	.navbar {
		background-color: var(--bg-panel);
		border-bottom: 1px solid var(--border-main);
		padding: 1rem 2rem;
		display: flex;
		justify-content: space-between;
		align-items: center;
		box-shadow: var(--shadow);
	}

	.navbar__content {
		display: flex;
		justify-content: space-between;
		align-items: center;
		width: 100%;
	}

	.navbar__left {
		display: flex;
		align-items: center;
		gap: 0.75rem;
	}

	.brand {
		display: flex;
		align-items: center;
		gap: 0.5rem;
		font-weight: 600;
		font-size: 1.125rem;
		color: var(--text-main);
		text-decoration: none;
	}

	.brand:hover {
		color: var(--indigo-main);
	}

	.brand__emoji {
		font-size: 1.25rem;
	}

	.navbar__right {
		display: flex;
		align-items: center;
		gap: 0.75rem;
	}

	.nav-link {
		padding: 0.5rem 1rem;
		border-radius: 0.375rem;
		font-size: 0.875rem;
		font-weight: 500;
		color: var(--indigo-main);
		background-color: var(--indigo-light);
		text-decoration: none;
	}

	.nav-link:hover {
		color: var(--indigo-hover);
		background-color: var(--bg-panel-hover);
	}

	.user-email {
		font-size: 0.875rem;
		color: var(--text-muted);
	}

	.theme-toggle,
	.logout-btn {
		padding: 0.5rem 1rem;
		border-radius: 0.375rem;
		border: none;
		font-size: 0.875rem;
		font-weight: 500;
		background-color: var(--bg-panel-hover);
		color: var(--text-muted);
		cursor: pointer;
		text-decoration: none;
	}

	.theme-toggle:hover {
		background-color: var(--border-main);
	}

	.logout-btn:hover {
		background-color: var(--bg-panel-hover);
		color: var(--text-main);
	}

	.main {
		max-width: 72rem;
		margin: 0 auto;
		padding: 1.5rem;
		display: grid;
		gap: 1.5rem;
		min-height: 100vh;
		background-color: var(--bg-body);
	}
</style>