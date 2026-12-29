<script lang="ts">
	const { children } = $props();
</script>

<div class="login-layout">
	<div class="login-layout__card">
		{@render children?.()}
	</div>
</div>

<style>
	.login-layout {
		min-height: 100vh;
		display: flex;
		align-items: center;
		justify-content: center;
		background-color: var(--bg-body);
	}

	.login-layout__card {
		max-width: 400px;
		margin: 2rem auto;
		padding: 2rem;
		background-color: var(--bg-panel);
		border: 1px solid var(--border-main);
		border-radius: 0.5rem;
		box-shadow: var(--shadow-md);
	}
</style>