<script lang="ts">
	interface Props {
		title: string;
		name: string;
		type?: 'email' | 'password' | 'text' | 'number' | 'date';
		error?: string;
		value?: string;
		oninput?: (value: string) => void;
	}

	const { title, name, type = 'text', error, value = '', oninput }: Props = $props();
</script>

<div>
	<label for={name} class="block text-sm font-medium text-gray-700">{title}</label>
	<input
		id={name}
		value={value}
		{name}
		{type}
		required
		oninput={(e) => oninput?.(e.currentTarget.value)}
		class="mt-1 block w-full rounded-md border-gray-300 shadow-sm focus:border-indigo-500 focus:ring-indigo-500"
	/>
	{#if error}
		<p class="text-red-500">{error}</p>
	{/if}
</div>