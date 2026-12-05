<script lang="ts">
	import type { HTMLInputAttributes, HTMLInputTypeAttribute } from 'svelte/elements';
	import * as InputGroup from '#lib/components/ui/input-group/index.js';
	import { useFieldContext } from './contexts.js';

	type InputType = Exclude<HTMLInputTypeAttribute, 'file'>;
	type Props = {
		id?: string;
	} & Omit<
		HTMLInputAttributes,
		| 'id'
		| 'name'
		| 'value'
		| 'oninput'
		| 'onblur'
		| 'aria-invalid'
		| 'aria-describedby'
		| 'type'
		| 'files'
	> & { type?: InputType };

	const field = useFieldContext<string>();
	let { id = field.name, ...props }: Props = $props();

	const errorId = $derived(`${id}-error`);
	const invalid = $derived(field.state.meta.isTouched && !field.state.meta.isValid);
</script>

<InputGroup.Input
	{...props}
	{id}
	name={field.name}
	value={field.state.value}
	onblur={field.handleBlur}
	oninput={(event) => field.handleChange(event.currentTarget.value)}
	aria-invalid={invalid ? 'true' : undefined}
	aria-describedby={invalid ? errorId : undefined}
/>
