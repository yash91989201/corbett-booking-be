<script lang="ts">
	import { parseDate, type DateValue } from '@internationalized/date';
	import type { ComponentProps } from 'svelte';
	import CalendarIcon from '@lucide/svelte/icons/calendar';
	import EraserIcon from '@lucide/svelte/icons/eraser';
	import InfoIcon from '@lucide/svelte/icons/info';
	import { Badge } from '#lib/components/ui/badge/index.js';
	import { Button } from '#lib/components/ui/button/index.js';
	import { RangeCalendar as DateCalendar } from '#lib/components/ui/range-calendar/index.js';
	import * as Popover from '#lib/components/ui/popover/index.js';
	import * as Tooltip from '#lib/components/ui/tooltip/index.js';
	import { cn } from '#lib/utils.js';
	import PickerTrigger, { type PickerTriggerProps } from './picker-trigger.svelte';

	type RangeValue = { start: DateValue | undefined; end: DateValue | undefined };

	let {
		ref = $bindable(null),
		start: startDate = $bindable(''),
		end: endDate = $bindable(''),
		minValue,
		maxValue,
		maxDays,
		weekStartsOn,
		'aria-label': ariaLabel,
		startLabel = 'Start date',
		endLabel = 'End date',
		placeholder = 'Select date range',
		endPlaceholder = 'Select end date',
		formatDuration = (days) => (days === 1 ? '1 day' : `${days} days`),
		instructions,
		class: className,
		...props
	}: PickerTriggerProps & {
		start?: string;
		end?: string;
		minValue?: DateValue;
		maxValue?: DateValue;
		maxDays?: number;
		weekStartsOn?: ComponentProps<typeof DateCalendar>['weekStartsOn'];
		startLabel?: string;
		endLabel?: string;
		placeholder?: string;
		endPlaceholder?: string;
		formatDuration?: (days: number) => string;
		instructions?: { empty: string; partial: string; complete: string };
	} = $props();

	function parseOrUndefined(value: string): DateValue | undefined {
		if (!/^\d{4}-\d{2}-\d{2}$/.test(value)) return undefined;
		try {
			return parseDate(value);
		} catch {
			return undefined;
		}
	}

	let range = $state<RangeValue | undefined>(
		parseOrUndefined(startDate)
			? { start: parseOrUndefined(startDate), end: parseOrUndefined(endDate) }
			: undefined
	);
	let open = $state(false);
	let numberOfMonths = $state(2);

	$effect(() => {
		const mq = window.matchMedia('(min-width: 768px)');
		const update = () => (numberOfMonths = mq.matches ? 2 : 1);
		update();
		mq.addEventListener('change', update);
		return () => mq.removeEventListener('change', update);
	});

	// Sync external resets; calendar selections are handled by applyRange.
	$effect(() => {
		const start = parseOrUndefined(startDate);
		const end = parseOrUndefined(endDate);
		if (
			range?.start?.toString() !== start?.toString() ||
			range?.end?.toString() !== end?.toString()
		) {
			range = start ? { start, end } : undefined;
		}
	});

	const endLimit = $derived(
		range?.start && !range.end && maxDays !== undefined
			? range.start.add({ days: maxDays })
			: undefined
	);
	const calendarMax = $derived(
		endLimit && (!maxValue || endLimit.compare(maxValue) < 0) ? endLimit : maxValue
	);

	function isDateDisabled(date: DateValue): boolean {
		if (!range?.start || range.end) return false;
		return date.compare(range.start) < 0 || (endLimit !== undefined && date.compare(endLimit) > 0);
	}

	function clearRange(): void {
		range = undefined;
		startDate = '';
		endDate = '';
	}

	function rangeKey(start?: string, end?: string): string {
		return `${start ?? ''}|${end ?? ''}`;
	}

	let ignoredRange: string | null = null;
	let ignoredTimer: ReturnType<typeof setTimeout> | undefined;

	function ignoreNextRange(key: string): void {
		// The calendar echoes its old internal range after a controlled clear.
		ignoredRange = key;
		if (ignoredTimer) clearTimeout(ignoredTimer);
		ignoredTimer = setTimeout(() => {
			ignoredRange = null;
			ignoredTimer = undefined;
		}, 0);
	}

	function applyRange(next: RangeValue | undefined): void {
		const nextKey = rangeKey(next?.start?.toString(), next?.end?.toString());
		if (ignoredRange !== null && nextKey === ignoredRange) {
			ignoredRange = null;
			return;
		}
		if (nextKey === rangeKey(startDate, endDate)) return;
		const previousStart = startDate;
		const previousHadEnd = endDate !== '';
		if (!next?.start) {
			// Clicking the selected end clears only the end.
			if (previousStart !== '' && previousHadEnd) {
				const start = parseOrUndefined(previousStart);
				range = start ? { start, end: undefined } : undefined;
				startDate = previousStart;
				endDate = '';
				return;
			}
			clearRange();
			return;
		}
		const start = next.start;
		const end = next.end;
		if (
			previousStart !== '' &&
			previousStart === start.toString() &&
			(!end || end.compare(start) === 0)
		) {
			// Clicking the selected start clears it.
			clearRange();
			ignoreNextRange(nextKey);
			return;
		}
		if (!end || end.compare(start) <= 0 ||
			(maxDays !== undefined && end.compare(start.add({ days: maxDays })) > 0)) {
			range = { start, end: undefined };
			startDate = start.toString();
			endDate = '';
			return;
		}
		range = { start, end };
		startDate = start.toString();
		endDate = end.toString();
	}

	const formatter = new Intl.DateTimeFormat('en-IN', {
		day: 'numeric',
		month: 'short',
		year: 'numeric'
	});
	function displayDate(value: string): string {
		return value === '' ? '' : formatter.format(new Date(`${value}T12:00:00`));
	}

	const days = $derived.by(() => {
		if (startDate === '' || endDate === '') return 0;
		return Math.round(
			(Date.parse(`${endDate}T00:00:00Z`) - Date.parse(`${startDate}T00:00:00Z`)) / 86_400_000
		);
	});
	const hasRange = $derived(days > 0);
	const triggerLabel = $derived(
		hasRange
			? `${displayDate(startDate)} – ${displayDate(endDate)}`
			: startDate !== ''
				? `${displayDate(startDate)} – ${endPlaceholder}`
				: placeholder
	);
	const hint = $derived(
		hasRange
			? (instructions?.complete ?? 'Date range selected.')
			: startDate !== ''
				? (instructions?.partial ?? 'Select an end date.')
				: (instructions?.empty ?? 'Select a start date, then an end date.')
	);
	const label = $derived(ariaLabel ?? 'Date range');
	const clearLabel = $derived(`Clear ${label.toLowerCase()}`);
</script>

<Popover.Root bind:open>
	<PickerTrigger bind:ref {...props} aria-label={label} class={cn('justify-start gap-2', className)}>
		<CalendarIcon class="size-4 shrink-0 opacity-50" aria-hidden="true" />
		<span class="truncate {startDate === '' ? 'text-muted-foreground' : ''}">
			{triggerLabel}
		</span>
	</PickerTrigger>
	<Popover.Content class="w-auto p-0" align="start">
		<div class="border-b border-border/60 bg-primary/5 px-3 py-3">
			<div class="flex items-center gap-1.5">
				<CalendarIcon class="size-3.5 shrink-0 text-primary" aria-hidden="true" />
				<p class="text-sm font-semibold text-primary">{label}</p>
			</div>
			<div class="mt-2 grid grid-cols-[1fr_auto_1fr] items-center gap-3">
				<div>
					<p class="text-[10px] font-medium uppercase tracking-wider text-muted-foreground">
						{startLabel}
					</p>
					<p
						class="mt-0.5 text-sm font-semibold tabular-nums {startDate === ''
							? 'text-muted-foreground'
							: 'text-foreground'}"
					>
						{displayDate(startDate) || 'Not selected'}
					</p>
				</div>
				<Badge
					variant={hasRange ? 'secondary' : 'outline'}
					class="justify-self-center tabular-nums {hasRange
						? 'border-primary/25 bg-primary/10 text-foreground'
						: 'text-muted-foreground'}"
				>
					{hasRange ? formatDuration(days) : '—'}
				</Badge>
				<div class="text-right">
					<p class="text-[10px] font-medium uppercase tracking-wider text-muted-foreground">
						{endLabel}
					</p>
					<p
						class="mt-0.5 text-sm font-semibold tabular-nums {endDate === ''
							? 'text-muted-foreground'
							: 'text-foreground'}"
					>
						{displayDate(endDate) || 'Not selected'}
					</p>
				</div>
			</div>
			<p
				class="mt-2.5 flex items-start gap-1.5 text-xs text-muted-foreground"
				aria-live="polite"
			>
				<InfoIcon class="mt-0.5 size-3.5 shrink-0 text-primary" aria-hidden="true" />
				<span>{hint}</span>
			</p>
		</div>

		<DateCalendar
			value={range}
			onValueChange={applyRange}
			{minValue}
			maxValue={calendarMax}
			isDateDisabled={isDateDisabled}
			numberOfMonths={numberOfMonths}
			{weekStartsOn}
			captionLayout="label"
			class="p-3"
		/>

		<div
			class="flex items-center justify-between gap-2 border-t border-border/60 px-3 py-2.5"
		>
			<div class="flex items-center gap-1">
				<Tooltip.Provider delayDuration={100}>
					<Tooltip.Root>
						<Tooltip.Trigger>
							{#snippet child({ props })}
								<Button
									{...props}
									type="button"
									variant="ghost"
									size="icon-sm"
									aria-label={clearLabel}
									onclick={clearRange}
									disabled={startDate === '' && endDate === ''}
								>
									<EraserIcon class="size-4" />
								</Button>
							{/snippet}
						</Tooltip.Trigger>
					<Tooltip.Content>{clearLabel}</Tooltip.Content>
					</Tooltip.Root>
				</Tooltip.Provider>
			</div>
			<Button type="button" size="sm" onclick={() => (open = false)}>Close</Button>
		</div>
	</Popover.Content>
</Popover.Root>
