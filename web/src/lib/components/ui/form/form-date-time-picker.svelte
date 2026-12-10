<script lang="ts">
	import type { ComponentProps } from 'svelte';
	import { TimePicker } from '#lib/components/ui/picker/index.js';
	import FormDatePicker from './form-date-picker.svelte';

	let {
		id,
		date = $bindable(''),
		time = $bindable(''),
		timeLabel = 'Time',
		disabled,
		required,
		...props
	}: Omit<ComponentProps<typeof FormDatePicker>, 'value' | 'layout'> & {
		date?: string;
		time?: string;
		timeLabel?: string;
	} = $props();
</script>

<FormDatePicker {id} bind:value={date} {disabled} {required} {...props}>
	{#snippet layout(dateControl, attrs)}
		<div class="flex gap-2">
			<div class="min-w-0 flex-1">
				{@render dateControl()}
			</div>
			<div class="w-32 shrink-0">
				<TimePicker
					id={`${id}-time`}
					bind:value={time}
					aria-label={timeLabel}
					{disabled}
					{required}
					{...attrs}
				/>
			</div>
		</div>
	{/snippet}
</FormDatePicker>
