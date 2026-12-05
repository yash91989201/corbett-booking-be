<script lang="ts">
	import ShieldIcon from '@lucide/svelte/icons/shield';
	import * as Sidebar from '#lib/components/ui/sidebar/index.js';
	import { config } from '#lib/config.js';
	import { roleHome, roleLabel } from '#lib/roles.js';
	import type { Account } from '#lib/types.js';

	let { account }: { account: Account } = $props();
</script>

<Sidebar.MenuButton size="lg">
	{#snippet child({ props })}
		<a href={roleHome(account.user.role)} {...props}>
			<span
				class="flex aspect-square size-8 items-center justify-center rounded-lg bg-sidebar-primary text-sidebar-primary-foreground"
			>
				<ShieldIcon class="size-4" />
			</span>
			<div class="min-w-0 flex-1 text-left">
				<span class="block truncate text-sm font-bold">{config.name}</span>
				<span class="block text-xs text-muted-foreground">{roleLabel(account.user.role)}</span>
			</div>
		</a>
	{/snippet}
</Sidebar.MenuButton>
