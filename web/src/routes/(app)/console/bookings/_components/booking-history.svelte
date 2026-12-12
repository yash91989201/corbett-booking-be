<script lang="ts">
	import { onMount } from 'svelte';
	import HistoryIcon from '@lucide/svelte/icons/history';
	import { api, ApiError } from '#lib/api.js';
	import { Badge, type BadgeVariant } from '#lib/components/ui/badge/index.js';
	import { Button } from '#lib/components/ui/button/index.js';
	import * as Empty from '#lib/components/ui/empty/index.js';
	import * as Trace from '#lib/components/ui/trace/index.js';
	import { formatIndiaDayTime } from '#lib/format.js';
	import type { BookingChangeEvent, BookingChangeField, BookingChangeList } from '#lib/types.js';

	let { bookingId }: { bookingId: string } = $props();

	let items = $state<BookingChangeEvent[]>([]);
	let cursor = $state<string | null>(null);
	let loading = $state(false);
	let error = $state('');

	const operationVariants: Record<BookingChangeField['operation'], BadgeVariant> = {
		create: 'default',
		update: 'secondary',
		delete: 'destructive',
		clear: 'outline'
	};

	function roleLabel(event: BookingChangeEvent): string {
		return `${event.actor_role.replaceAll('_', ' ')} edit`;
	}

	async function load(more = false) {
		if (loading) {
			return;
		}
		loading = true;
		error = '';
		try {
			const answer = await api.get<BookingChangeList>(
				`/api/v1/bookings/${encodeURIComponent(bookingId)}/changes`,
				{ query: { limit: 50, cursor: more ? (cursor ?? undefined) : undefined } }
			);
			items = more ? [...items, ...answer.items] : answer.items;
			cursor = answer.next_cursor;
		} catch (cause) {
			error =
				cause instanceof ApiError ? cause.message : 'Change history could not be loaded.';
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
					<HistoryIcon />
				</Empty.Media>
				<Empty.Title>No staff edits yet</Empty.Title>
				<Empty.Description>
					Edits to this booking appear here with the fields that changed.
				</Empty.Description>
			</Empty.Header>
		</Empty.Root>
	{/if}

	{#if items.length > 0}
		<Trace.Root aria-label="Staff edits">
			{#each items as event (event.id)}
				<Trace.Collapsible>
					<Trace.CollapsibleTrigger class="w-full flex-wrap">
						<Trace.Title class="flex-1 capitalize">{roleLabel(event)}</Trace.Title>
						<Trace.Description>
							{event.changes.length}
							{event.changes.length === 1 ? 'field' : 'fields'}
						</Trace.Description>
						<Trace.Description>{formatIndiaDayTime(event.occurred_at)}</Trace.Description>
					</Trace.CollapsibleTrigger>
					<Trace.CollapsibleContent>
						<dl class="grid gap-2">
							{#each event.changes as change, index (index)}
								<div class="flex flex-wrap items-center gap-x-2 gap-y-1">
									<dt class="font-mono text-xs text-foreground">{change.field}</dt>
									<Badge
										variant={operationVariants[change.operation]}
										class="h-5 px-1.5 text-[10px] capitalize"
									>
										{change.operation}
									</Badge>
									{#if change.old_name !== undefined || change.new_name !== undefined}
										<dd class="text-xs">
											{change.old_name ?? '—'} → {change.new_name ?? '—'}
										</dd>
									{/if}
								</div>
							{/each}
						</dl>
					</Trace.CollapsibleContent>
				</Trace.Collapsible>
			{/each}
		</Trace.Root>
	{/if}

	{#if cursor}
		<Button variant="outline" size="sm" disabled={loading} onclick={() => load(true)}>
			{loading ? 'Loading…' : 'Load older edits'}
		</Button>
	{:else if loading}
		<p class="text-sm text-muted-foreground">Loading…</p>
	{/if}
</div>
