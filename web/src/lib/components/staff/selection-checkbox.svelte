<script lang="ts">
	import { Checkbox } from '#lib/components/ui/checkbox/index.js';

	let {
		checked,
		indeterminate = false,
		label,
		onchange
	}: {
		checked: boolean;
		indeterminate?: boolean;
		label: string;
		onchange: (checked: boolean) => void;
	} = $props();
</script>

<Checkbox
	{checked}
	{indeterminate}
	aria-label={label}
	onCheckedChange={(value) => onchange(value === true)}
/>
