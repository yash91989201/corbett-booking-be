<script lang="ts">
	import { onMount } from 'svelte';
	import ScrollTextIcon from '@lucide/svelte/icons/scroll-text';
	import { api, ApiError } from '#lib/api.js';
	import { Badge } from '#lib/components/ui/badge/index.js';
	import { Button } from '#lib/components/ui/button/index.js';
	import * as Empty from '#lib/components/ui/empty/index.js';
	import * as Trace from '#lib/components/ui/trace/index.js';
	import { formatIndiaDayTime } from '#lib/format.js';
	import type { BookingRunLog, BookingRunLogList } from '#lib/types.js';

	let { bookingId }: { bookingId: string } = $props();

	let items = $state<BookingRunLog[]>([]);
	let cursor = $state<string | null>(null);
	let loading = $state(false);
	let error = $state('');

	async function load(more = false) {
		if (loading) {
			return;
		}
		loading = true;
		error = '';
		try {
			const answer = await api.get<BookingRunLogList>(
				`/api/v1/bookings/${encodeURIComponent(bookingId)}/logs`,
				{ query: { limit: 50, cursor: more ? (cursor ?? undefined) : undefined } }
			);
			items = more ? [...items, ...answer.items] : answer.items;
			cursor = answer.next_cursor;
		} catch (cause) {
			error = cause instanceof ApiError ? cause.message : 'Run logs could not be loaded.';
		} finally {
			loading = false;
		}
	}

	onMount(() => {
		void load();
	});
</script>

<div class="space-y-3">
	{#if error}
		<div class="flex flex-wrap items-center justify-between gap-3 rounded-lg border p-4">
			<p class="text-sm text-destructive">{error}</p>
			<Button variant="outline" size="sm" onclick={() => load(items.length > 0)}>Retry</Button>
		</div>
	{:else if !loading && items.length === 0}
		<Empty.Root class="border">
			<Empty.Header>
				<Empty.Media variant="icon">
					<ScrollTextIcon />
				</Empty.Media>
				<Empty.Title>No automation steps yet</Empty.Title>
				<Empty.Description>
					Each automation step appears here with its outcome and timing.
				</Empty.Description>
			</Empty.Header>
		</Empty.Root>
	{/if}

	{#if items.length > 0}
		<Trace.Root aria-label="Automation steps">
			{#each items as entry (entry.id)}
				<Trace.Line
					class="w-full flex-wrap rounded-lg border border-border/60 bg-muted/20 px-3 py-2.5"
				>
					<Trace.Title class="flex-1">{entry.phase} · {entry.step}</Trace.Title>
					<Badge variant="outline" class="h-5 px-1.5 text-[10px]">{entry.outcome}</Badge>
					<Trace.Description class="tabular-nums">{entry.duration_ms} ms</Trace.Description>
					<Trace.Description>{formatIndiaDayTime(entry.created_at)}</Trace.Description>
					<Trace.Description class="w-full font-mono text-[11px] break-all">
						{entry.event_id}
					</Trace.Description>
				</Trace.Line>
			{/each}
		</Trace.Root>
	{/if}

	{#if cursor}
		<Button variant="outline" size="sm" disabled={loading} onclick={() => load(true)}>
			{loading ? 'Loading…' : 'Load newer steps'}
		</Button>
	{:else if loading}
		<p class="text-sm text-muted-foreground">Loading…</p>
	{/if}
</div>
