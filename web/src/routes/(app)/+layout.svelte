<script lang="ts">
	import { page } from '$app/state';
	import AppShell from '#lib/components/app/app-shell.svelte';
	import { session } from '#lib/session.svelte.js';
	import type { LayoutProps } from './$types';

	let { children }: LayoutProps = $props();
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
