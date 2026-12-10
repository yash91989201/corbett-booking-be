<script lang="ts">
	import { Badge } from '#lib/components/ui/badge/index.js';
	import type { BookingKind } from '#lib/types.js';

	let { kind }: { kind: BookingKind } = $props();
</script>

{#if kind === 'TEST'}
	<Badge variant="outline">Test</Badge>
{/if}
