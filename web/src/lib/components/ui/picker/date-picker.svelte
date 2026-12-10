<script lang="ts">
	import {
		getLocalTimeZone,
		parseDate,
		today,
		type DateValue
	} from '@internationalized/date';
	import CalendarIcon from '@lucide/svelte/icons/calendar';
	import { cn } from '#lib/utils.js';
	import { Button } from '#lib/components/ui/button/index.js';
	import { Calendar as DateCalendar } from '#lib/components/ui/calendar/index.js';
	import * as Popover from '#lib/components/ui/popover/index.js';
	import PickerTrigger, { type PickerTriggerProps } from './picker-trigger.svelte';

	let {
		ref = $bindable(null),
		value = $bindable(''),
		placeholder = 'Select date',
		class: className,
		...props
	}: PickerTriggerProps & { value?: string; placeholder?: string } = $props();

	const display = new Intl.DateTimeFormat('en-IN', {
		day: '2-digit',
		month: 'short',
		year: 'numeric'
	});
	let open = $state(false);
	let selected = $state<DateValue | undefined>(value ? parseDate(value) : undefined);

	$effect(() => {
		selected = value ? parseDate(value) : undefined;
	});
</script>

<Popover.Root bind:open>
	<PickerTrigger bind:ref {...props} class={cn('justify-start', className)}>
		<CalendarIcon class="size-4 opacity-50" aria-hidden="true" />
		{selected ? display.format(selected.toDate(getLocalTimeZone())) : placeholder}
	</PickerTrigger>
	<Popover.Content class="w-auto p-0" align="start">
		<DateCalendar
			type="single"
			bind:value={selected}
			placeholder={selected ?? today(getLocalTimeZone())}
			captionLayout="dropdown"
			onValueChange={(next) => {
				if (next) {
					value = next.toString();
					open = false;
				}
			}}
		/>
		{#if value}
			<div class="border-t p-1">
				<Button
					variant="ghost"
					size="sm"
					class="w-full"
					onclick={() => {
						value = '';
						open = false;
					}}
				>
					Clear
				</Button>
			</div>
		{/if}
	</Popover.Content>
</Popover.Root>
