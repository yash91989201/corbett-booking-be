<script lang="ts">
	import '../app.css';
	import { invalidateAll } from '$app/navigation';
	import { QueryClientProvider } from '@tanstack/svelte-query';
	import Toaster from '#lib/components/app/toaster.svelte';
	import { queryClient } from '#lib/query.js';
	import type { LayoutProps } from './$types';

	let { children }: LayoutProps = $props();

	// Back or Forward can restore a page from the browser cache, for example
	// the app after a sign-out. Drop cached protected data and load the page
	// again so the guards ask the server.
	function pageshow(event: PageTransitionEvent) {
		if (event.persisted) {
			queryClient.clear();
			invalidateAll();
		}
	}
</script>

<svelte:window onpageshow={pageshow} />

<QueryClientProvider client={queryClient}>
	{@render children()}
	<Toaster />
</QueryClientProvider>
