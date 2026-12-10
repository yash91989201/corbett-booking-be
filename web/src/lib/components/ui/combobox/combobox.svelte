<script lang="ts">
	import ChevronsUpDownIcon from '@lucide/svelte/icons/chevrons-up-down';
	import { Button } from '#lib/components/ui/button/index.js';
	import * as Command from '#lib/components/ui/command/index.js';
	import * as Popover from '#lib/components/ui/popover/index.js';
	import * as ScrollArea from '#lib/components/ui/scroll-area/index.js';
	import { cn } from '#lib/utils.js';
	import type { ComboboxOption } from './types.js';

	let {
		id,
		name,
		options,
		value = $bindable(''),
		placeholder = 'Select',
		searchPlaceholder = 'Search…',
		emptyText = 'No match found.',
		disabled = false,
		required = false,
		'aria-invalid': ariaInvalid,
		'aria-describedby': ariaDescribedby,
		onSelect,
		class: className
	}: {
		id: string;
		name: string;
		options: ComboboxOption[];
		value?: string;
		placeholder?: string;
		searchPlaceholder?: string;
		emptyText?: string;
		disabled?: boolean;
		required?: boolean;
		'aria-invalid'?: 'true' | undefined;
		'aria-describedby'?: string | undefined;
		onSelect?: (value: string) => void;
		class?: string;
	} = $props();

	let open = $state(false);
	const selected = $derived(options.find((option) => option.value === value));
	let visibleCount = $state<number | null>(null);
	const listHeight = $derived(
		`${Math.min(Math.max(visibleCount ?? options.length, 1), 7) * 36 + 8}px`
	);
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
				class={cn(
					'w-full justify-between rounded-3xl border-transparent bg-input/50 font-normal hover:bg-input/60 dark:bg-input/50 dark:hover:bg-input/60',
					className
				)}
				{disabled}
				aria-required={required ? 'true' : undefined}
				aria-invalid={ariaInvalid}
				aria-describedby={ariaDescribedby}
			>
				<span class="truncate">{selected?.label ?? (value !== '' ? value : placeholder)}</span>
				<ChevronsUpDownIcon class="size-4 shrink-0 opacity-50" aria-hidden="true" />
			</Button>
		{/snippet}
	</Popover.Trigger>
	<Popover.Content class="w-(--bits-popover-anchor-width) p-0" align="start">
		<Command.Root onStateChange={(state) => (visibleCount = state.filtered.count)}>
			<Command.Input placeholder={searchPlaceholder} autofocus />
			<div class="w-full" style="height: {listHeight}">
				<ScrollArea.Root class="h-full">
					<Command.List class="max-h-none overflow-x-visible overflow-y-visible">
						<Command.Empty>{emptyText}</Command.Empty>
						<Command.Group>
							{#each options as option (option.value)}
								<Command.Item
									value={option.label}
									disabled={option.disabled}
									onSelect={() => {
										value = option.value;
										onSelect?.(option.value);
										open = false;
									}}
								>
									{option.label}
								</Command.Item>
							{/each}
						</Command.Group>
					</Command.List>
				</ScrollArea.Root>
			</div>
		</Command.Root>
	</Popover.Content>
</Popover.Root>
