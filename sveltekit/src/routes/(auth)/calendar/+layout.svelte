<script lang="ts">
	import { page } from '$app/state';
	import { goto } from '$app/navigation';

	let { children } = $props();

	const views = [
		{ href: '/calendar/scroll', label: 'Scroll' },
		{ href: '/calendar/day', label: 'Day' },
		{ href: '/calendar/week', label: 'Week' },
		{ href: '/calendar/month', label: 'Month' },
		{ href: '/calendar/semester', label: 'Semester' },
	];

	const path = $derived(page.url.pathname);
</script>

<div class="cal-layout">
	<nav class="cal-nav">
		{#each views as v}
			<a
				href={v.href}
				onclick={(e) => {
					e.preventDefault();
					goto(v.href);
				}}
				class="cal-nav__link"
				class:cal-nav__link--active={path.startsWith(v.href)}
			>
				{v.label}
			</a>
		{/each}
	</nav>

	{@render children?.()}
</div>

<style>
	.cal-nav {
		display: flex;
		gap: 0.5rem;
		padding: 1rem 1.5rem 0;
		max-width: 72rem;
		margin: 0 auto;
	}

	.cal-nav__link {
		padding: 0.375rem 0.75rem;
		border-radius: 0.375rem;
		font-size: 0.875rem;
		font-weight: 500;
		color: var(--text-muted);
		background-color: var(--bg-panel);
		border: 1px solid var(--border-main);
		text-decoration: none;
	}

	.cal-nav__link:hover {
		color: var(--text-main);
		background-color: var(--bg-panel-hover);
	}

	.cal-nav__link--active {
		color: var(--indigo-main);
		background-color: var(--indigo-light);
		border-color: var(--indigo-main);
	}
</style>
