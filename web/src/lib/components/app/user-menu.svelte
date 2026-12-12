<script lang="ts">
	import ChevronsUpDownIcon from '@lucide/svelte/icons/chevrons-up-down';
	import LogOutIcon from '@lucide/svelte/icons/log-out';
	import * as DropdownMenu from '#lib/components/ui/dropdown-menu/index.js';
	import * as Sidebar from '#lib/components/ui/sidebar/index.js';
	import { logout } from '#lib/logout.js';
	import { roleLabel } from '#lib/roles.js';
	import type { Account } from '#lib/types.js';
	import UserAvatar from './user-avatar.svelte';

	let { account }: { account: Account } = $props();

	const sidebar = Sidebar.useSidebar();
</script>

<DropdownMenu.Root>
	<DropdownMenu.Trigger>
		{#snippet child({ props })}
			<Sidebar.MenuButton
				size="lg"
				class="data-[state=open]:bg-sidebar-accent data-[state=open]:text-sidebar-accent-foreground"
				{...props}
			>
				<UserAvatar {account} />
				<div class="grid flex-1 text-start text-sm leading-tight">
					<span class="truncate font-medium">{account.user.name}</span>
					<span class="truncate text-xs text-muted-foreground">{account.user.email}</span>
				</div>
				<ChevronsUpDownIcon class="ms-auto size-4" />
			</Sidebar.MenuButton>
		{/snippet}
	</DropdownMenu.Trigger>
	<DropdownMenu.Content
		class="min-w-56"
		side={sidebar.isMobile ? 'bottom' : 'right'}
		align="end"
	>
		<DropdownMenu.Label class="p-0 font-normal">
			<div class="flex items-center gap-2 px-1 py-1.5 text-start text-sm">
				<UserAvatar {account} />
				<div class="grid flex-1 text-start leading-tight">
					<span class="truncate font-medium">{account.user.name}</span>
					<span class="truncate text-xs text-muted-foreground">{account.user.email}</span>
					<span class="truncate text-xs text-muted-foreground">{roleLabel(account.user.role)}</span>
				</div>
			</div>
		</DropdownMenu.Label>
		<DropdownMenu.Separator />
		<DropdownMenu.Item onSelect={logout}>
			<LogOutIcon class="size-4" />
			Log out
		</DropdownMenu.Item>
	</DropdownMenu.Content>
</DropdownMenu.Root>
