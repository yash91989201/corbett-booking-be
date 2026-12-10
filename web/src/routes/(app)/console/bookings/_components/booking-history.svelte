<script lang="ts">
	import { onMount } from 'svelte';
	import { api, ApiError } from '#lib/api.js';
	import { Button } from '#lib/components/ui/button/index.js';
	import { formatIndiaDayTime } from '#lib/format.js';
	import type { BookingChangeEvent, BookingChangeList } from '#lib/types.js';

	let { bookingId }: { bookingId: string } = $props();

	let items = $state<BookingChangeEvent[]>([]);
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
		<p class="rounded-lg border border-dashed p-6 text-center text-sm text-muted-foreground">
			No staff edits recorded yet.
		</p>
	{/if}

	{#if items.length > 0}
		<ol class="space-y-3">
			{#each items as event (event.id)}
				<li class="rounded-lg border p-4">
					<div class="flex flex-wrap items-baseline justify-between gap-2">
						<span class="text-sm font-medium">{event.actor_role} edit</span>
						<time class="text-xs text-muted-foreground"
							>{formatIndiaDayTime(event.occurred_at)}</time
						>
					</div>
					<ul class="mt-2 space-y-1">
						{#each event.changes as change, index (index)}
							<li class="text-sm text-muted-foreground">
								<span class="font-mono text-xs text-foreground">{change.field}</span>
								<span>{change.operation}</span>
								{#if change.old_name !== undefined || change.new_name !== undefined}
									<span>
										{change.old_name ?? '—'} → {change.new_name ?? '—'}
									</span>
								{/if}
							</li>
						{/each}
					</ul>
				</li>
			{/each}
		</ol>
	{/if}

	{#if cursor}
		<Button variant="outline" size="sm" disabled={loading} onclick={() => load(true)}>
			{loading ? 'Loading…' : 'Load older edits'}
		</Button>
	{:else if loading}
		<p class="text-sm text-muted-foreground">Loading…</p>
	{/if}
</div>
