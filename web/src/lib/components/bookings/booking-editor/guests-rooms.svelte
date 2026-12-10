<script lang="ts">
	import ChevronsUpDownIcon from '@lucide/svelte/icons/chevrons-up-down';
	import BedDoubleIcon from '@lucide/svelte/icons/bed-double';
	import EraserIcon from '@lucide/svelte/icons/eraser';
	import InfoIcon from '@lucide/svelte/icons/info';
	import MinusIcon from '@lucide/svelte/icons/minus';
	import PlusIcon from '@lucide/svelte/icons/plus';
	import UsersIcon from '@lucide/svelte/icons/users';
	import { Badge } from '#lib/components/ui/badge/index.js';
	import { Button } from '#lib/components/ui/button/index.js';
	import * as Popover from '#lib/components/ui/popover/index.js';
	import { Separator } from '#lib/components/ui/separator/index.js';
	import * as Tooltip from '#lib/components/ui/tooltip/index.js';
	import { requiredRoomCount } from '#lib/booking.js';
	import type { PaxCategory, PaxCounts } from '#lib/types.js';

	const paxKeys = ['indian', 'foreigner', 'senior_citizen', 'student', 'children'] as const;
	const typeLabels: Record<PaxCategory, string> = {
		indian: 'Indian',
		foreigner: 'Foreigner',
		senior_citizen: 'Senior Citizen (Indian)',
		student: 'Student (Indian)',
		children: 'Children'
	};

	let {
		id,
		name,
		paxCounts,
		passengerCount,
		roomCount = $bindable('1'),
		disabled = false,
		invalid = false,
		describedby,
		onAdd,
		onRemove,
		onClear
	}: {
		id: string;
		name: string;
		paxCounts: PaxCounts;
		passengerCount: number;
		roomCount?: string;
		disabled?: boolean;
		invalid?: boolean;
		describedby?: string;
		onAdd: (category: PaxCategory) => void;
		onRemove: (category: PaxCategory) => void;
		onClear: () => void;
	} = $props();

	let open = $state(false);
	const children = $derived(paxCounts.children);
	const adults = $derived(passengerCount - children);
	const minRooms = $derived(requiredRoomCount(passengerCount));
	const rooms = $derived(
		Math.min(3, Math.max(minRooms, Number(roomCount) || 1))
	);
	const summary = $derived(
		[
			`${adults} ${adults === 1 ? 'adult' : 'adults'}`,
			...(children > 0 ? [`${children} ${children === 1 ? 'child' : 'children'}`] : []),
			`${rooms} ${rooms === 1 ? 'room' : 'rooms'}`
		].join(' · ')
	);
	const addDisabled = (category: PaxCategory): boolean =>
		disabled || passengerCount >= 6 || (category === 'children' && children >= 4);
	const removeDisabled = (category: PaxCategory): boolean =>
		disabled || passengerCount <= 1 || paxCounts[category] === 0;
	const typeNoun = (category: PaxCategory): string =>
		category === 'children' ? 'child' : typeLabels[category];
	const clearDisabled = $derived(
		disabled || (passengerCount === 1 && paxCounts.indian === 1)
	);

	function changeRooms(delta: number): void {
		roomCount = String(Math.min(3, Math.max(minRooms, rooms + delta)));
	}
</script>

<Popover.Root bind:open>
	<Popover.Trigger>
		{#snippet child({ props })}
			<Button
				{...props}
				{id}
				{name}
				type="button"
				variant="outline"
				class="h-9 w-full justify-between rounded-3xl border-transparent bg-input/50 font-normal hover:bg-input/60 dark:bg-input/50 dark:hover:bg-input/60"
				{disabled}
				aria-required="true"
				aria-invalid={invalid ? 'true' : undefined}
				aria-describedby={describedby}
			>
				<span class="flex min-w-0 items-center gap-2">
					<UsersIcon class="size-4 shrink-0 opacity-60" aria-hidden="true" />
					<span class="truncate">{summary}</span>
				</span>
				<ChevronsUpDownIcon class="size-4 shrink-0 opacity-50" aria-hidden="true" />
			</Button>
		{/snippet}
	</Popover.Trigger>
	<Popover.Content
		class="w-80 max-w-[calc(100vw-2rem)] p-0"
		align="start"
		sideOffset={6}
	>
		<div class="border-b border-border/60 bg-primary/5 px-4 py-3">
			<div class="flex items-start justify-between gap-3">
				<div class="min-w-0">
					<p class="text-sm font-semibold text-primary">Guests &amp; rooms</p>
					<p class="mt-0.5 flex items-start gap-1.5 text-xs text-muted-foreground">
						<InfoIcon class="mt-0.5 size-3.5 shrink-0 text-primary" aria-hidden="true" />
						<span>Up to 6 guests, including up to 4 children.</span>
					</p>
				</div>
				<Badge
					variant="secondary"
					class="shrink-0 border-primary/25 bg-primary/10 tabular-nums text-foreground"
				>
					{passengerCount}/6
				</Badge>
			</div>
			<p class="mt-2 flex min-w-0 items-center gap-1.5 text-xs">
				<UsersIcon class="size-3.5 shrink-0 text-muted-foreground" aria-hidden="true" />
				<span class="truncate font-medium" aria-live="polite">{summary}</span>
			</p>
		</div>

		<div class="px-4 py-3">
			<p class="text-[10px] font-medium uppercase tracking-wider text-muted-foreground">
				Guests
			</p>
			<div class="mt-1">
				{#each paxKeys as category (category)}
					<div class="flex min-h-10 items-center justify-between gap-3">
						<div class="flex min-w-0 items-baseline gap-1.5">
							<span class="truncate text-sm">{typeLabels[category]}</span>
							{#if category === 'children'}
								<span class="shrink-0 text-xs text-muted-foreground">max 4</span>
							{/if}
						</div>
						<div class="flex shrink-0 items-center gap-1">
							<Button
								type="button"
								variant="outline"
								size="icon-sm"
								class="rounded-full"
								aria-label={`Remove one ${typeNoun(category)}`}
								disabled={removeDisabled(category)}
								onclick={() => onRemove(category)}
							>
								<MinusIcon class="size-4" />
							</Button>
							<span class="w-5 text-center text-sm font-medium tabular-nums" aria-live="polite">
								{paxCounts[category]}
							</span>
							<Button
								type="button"
								variant="outline"
								size="icon-sm"
								class="rounded-full"
								aria-label={`Add one ${typeNoun(category)}`}
								disabled={addDisabled(category)}
								onclick={() => onAdd(category)}
							>
								<PlusIcon class="size-4" />
							</Button>
						</div>
					</div>
				{/each}
			</div>

			<Separator class="my-3" />

			<div class="flex min-h-10 items-center justify-between gap-3">
				<div class="min-w-0">
					<div class="flex items-center gap-2">
						<BedDoubleIcon class="size-4 text-primary" aria-hidden="true" />
						<span class="text-sm">Rooms</span>
					</div>
					<p class="mt-0.5 text-[10px] text-muted-foreground">
						2 guests per room; follows guest count.
					</p>
				</div>
				<div class="flex shrink-0 items-center gap-1">
					<Button
						type="button"
						variant="outline"
						size="icon-sm"
						class="rounded-full"
						aria-label="Remove one room"
						disabled={disabled || rooms <= minRooms}
						onclick={() => changeRooms(-1)}
					>
						<MinusIcon class="size-4" />
					</Button>
					<span class="w-5 text-center text-sm font-medium tabular-nums" aria-live="polite">
						{rooms}
					</span>
					<Button
						type="button"
						variant="outline"
						size="icon-sm"
						class="rounded-full"
						aria-label="Add one room"
						disabled={disabled || rooms >= 3}
						onclick={() => changeRooms(1)}
					>
						<PlusIcon class="size-4" />
					</Button>
				</div>
			</div>
		</div>

		<div class="flex items-center justify-between gap-2 border-t border-border/60 px-4 py-2.5">
			<Tooltip.Provider delayDuration={100}>
				<Tooltip.Root>
					<Tooltip.Trigger>
						{#snippet child({ props })}
							<Button
								{...props}
								type="button"
								variant="ghost"
								size="icon-sm"
								aria-label="Clear guests, keeping one adult"
								disabled={clearDisabled}
								onclick={onClear}
							>
								<EraserIcon class="size-4" />
							</Button>
						{/snippet}
					</Tooltip.Trigger>
					<Tooltip.Content>Clear guests, keeping one adult</Tooltip.Content>
				</Tooltip.Root>
			</Tooltip.Provider>
			<Button type="button" size="sm" onclick={() => (open = false)}>Close</Button>
		</div>
	</Popover.Content>
</Popover.Root>
