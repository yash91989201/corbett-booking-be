<script lang="ts">
	import { Badge } from '#lib/components/ui/badge/index.js';

	let { temporary }: { temporary: boolean } = $props();
</script>

<Badge>{temporary ? 'Temporary' : 'Set'}</Badge>
