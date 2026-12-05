<script lang="ts">
	import { goto } from '$app/navigation';
	import { page } from '$app/state';
	import AppShell from '#lib/components/app/app-shell.svelte';
	import { session } from '#lib/session.svelte.js';
	import type { LayoutProps } from './$types';

	let { children }: LayoutProps = $props();

	// A list request can discover an expired session after the page loaded.
	$effect(() => {
		if (!session.account) {
			goto('/login');
		}
	});
</script>

{#if session.account}
	<AppShell
		account={session.account}
		supportEmail={session.meta?.support_email}
		title={page.data.title ?? ''}
	>
		{@render children()}
	</AppShell>
{/if}
