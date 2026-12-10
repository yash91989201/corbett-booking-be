<script lang="ts">
	import ChevronDownIcon from '@lucide/svelte/icons/chevron-down';
	import ChevronUpIcon from '@lucide/svelte/icons/chevron-up';
	import ClockIcon from '@lucide/svelte/icons/clock';
	import { cn } from '#lib/utils.js';
	import { Button } from '#lib/components/ui/button/index.js';
	import * as Popover from '#lib/components/ui/popover/index.js';
	import * as RadioGroup from '#lib/components/ui/radio-group/index.js';
	import PickerTrigger, { type PickerTriggerProps } from './picker-trigger.svelte';

	let {
		ref = $bindable(null),
		value = $bindable(''),
		'aria-label': label = 'Time',
		class: className,
		...props
	}: PickerTriggerProps & { value?: string } = $props();

	const periods = ['AM', 'PM'] as const;

	function parse(value: string): { hour: number; minute: number; period: 'AM' | 'PM' } | null {
		const match = /^(\d{2}):(\d{2})$/.exec(value);
		if (!match) return null;
		const hour24 = Number(match[1]);
		const minute = Number(match[2]);
		if (hour24 > 23 || minute > 59) return null;
		return {
			hour: hour24 % 12 || 12,
			minute,
			period: hour24 >= 12 ? 'PM' : 'AM'
		};
	}

	let open = $state(false);
	let resetValue = $state(value);
	let parts = $state(parse(value) ?? { hour: 9, minute: 0, period: 'AM' as 'AM' | 'PM' });

	$effect(() => {
		const next = parse(value);
		if (next) parts = next;
	});

	const parsed = $derived(parse(value));
	const display = $derived(
		parsed === null ? '' : `${parsed.hour}:${String(parsed.minute).padStart(2, '0')} ${parsed.period}`
	);
	const pad = (value: number): string => String(value).padStart(2, '0');

	function commit(next: { hour: number; minute: number; period: 'AM' | 'PM' }): void {
		parts = next;
		const hour12 = next.hour % 12;
		const hour24 = next.period === 'PM' ? (hour12 === 0 ? 12 : hour12 + 12) : hour12;
		value = `${pad(hour24)}:${pad(next.minute)}`;
	}

	function stepHour(delta: number): void {
		commit({ ...parts, hour: ((parts.hour - 1 + delta + 12) % 12) + 1 });
	}

	function stepMinute(delta: number): void {
		commit({ ...parts, minute: (parts.minute + delta + 60) % 60 });
	}

	function resetTime(): void {
		const next = parse(resetValue);
		if (next) parts = next;
		value = resetValue;
	}
</script>

<Popover.Root
	bind:open
	onOpenChange={(next) => {
		if (next) resetValue = value;
	}}
>
	<PickerTrigger bind:ref {...props} aria-label={label} class={cn('justify-between', className)}>
		<span class="truncate {display === '' ? 'text-muted-foreground' : ''}">
			{display === '' ? '--:-- --' : display}
		</span>
		<ClockIcon class="size-4 shrink-0 opacity-50" aria-hidden="true" />
	</PickerTrigger>
	<Popover.Content class="w-60 p-3" align="end">
		<div class="flex items-center justify-center gap-2.5">
			<div
				class="overflow-hidden rounded-xl border border-border/70 bg-background"
				role="group"
				aria-label="Hour"
			>
				<Button
					type="button"
					variant="ghost"
					size="icon-sm"
					class="w-full rounded-none"
					aria-label="Increase hour"
					onclick={() => stepHour(1)}
				>
					<ChevronUpIcon class="size-4" aria-hidden="true" />
				</Button>
				<div
					class="flex h-10 min-w-14 items-center justify-center border-y border-border/70 px-3 text-base font-medium tabular-nums"
				>
					{parts.hour}
				</div>
				<Button
					type="button"
					variant="ghost"
					size="icon-sm"
					class="w-full rounded-none"
					aria-label="Decrease hour"
					onclick={() => stepHour(-1)}
				>
					<ChevronDownIcon class="size-4" aria-hidden="true" />
				</Button>
			</div>

			<span class="text-sm text-muted-foreground" aria-hidden="true">:</span>

			<div
				class="overflow-hidden rounded-xl border border-border/70 bg-background"
				role="group"
				aria-label="Minute"
			>
				<Button
					type="button"
					variant="ghost"
					size="icon-sm"
					class="w-full rounded-none"
					aria-label="Increase minute"
					onclick={() => stepMinute(1)}
				>
					<ChevronUpIcon class="size-4" aria-hidden="true" />
				</Button>
				<div
					class="flex h-10 min-w-14 items-center justify-center border-y border-border/70 px-3 text-base font-medium tabular-nums"
				>
					{pad(parts.minute)}
				</div>
				<Button
					type="button"
					variant="ghost"
					size="icon-sm"
					class="w-full rounded-none"
					aria-label="Decrease minute"
					onclick={() => stepMinute(-1)}
				>
					<ChevronDownIcon class="size-4" aria-hidden="true" />
				</Button>
			</div>

			<RadioGroup.Root
				value={parts.period}
				onValueChange={(next) => commit({ ...parts, period: next as 'AM' | 'PM' })}
				aria-label="AM or PM"
				class="ml-1 grid w-auto gap-1.5"
			>
				{#each periods as period (period)}
					<div class="flex items-center gap-1.5">
						<RadioGroup.Item value={period} aria-label={period} />
						<span class="text-xs text-muted-foreground">{period}</span>
					</div>
				{/each}
			</RadioGroup.Root>
		</div>

		<div class="mt-2 flex items-center justify-between border-t border-border/60 pt-2">
			<Button
				type="button"
				variant="ghost"
				size="sm"
				onclick={resetTime}
				disabled={value === resetValue}
			>
				Reset
			</Button>
			<Button type="button" variant="outline" size="sm" onclick={() => (open = false)}>Done</Button>
		</div>
	</Popover.Content>
</Popover.Root>
