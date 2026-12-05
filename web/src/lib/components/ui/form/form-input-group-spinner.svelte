<script lang="ts">
	import * as InputGroup from '#lib/components/ui/input-group/index.js';
	import { Spinner } from '#lib/components/ui/spinner/index.js';
	import { useFieldContext } from './contexts.js';

	const field = useFieldContext<string>();
</script>

{#if field.state.meta.isValidating}
	<InputGroup.Addon align="inline-end">
		<Spinner />
	</InputGroup.Addon>
{/if}
