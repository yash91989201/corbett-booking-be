<script lang="ts">
	import LogOutIcon from '@lucide/svelte/icons/log-out';
	import type { Snippet } from 'svelte';
	import * as Sidebar from '#lib/components/ui/sidebar/index.js';
	import { logout } from '#lib/logout.js';
	import type { Account } from '#lib/types.js';
	import AppHeader from './app-header.svelte';
	import SidebarIdentity from './sidebar-identity.svelte';
	import SidebarNavigation from './sidebar-navigation.svelte';
	import UserMenu from './user-menu.svelte';

	let { account, title, children }: { account: Account; title: string; children: Snippet } = $props();

	let sidebarOpen = $state(false);
</script>

<Sidebar.Provider
	bind:open={sidebarOpen}
	style="--sidebar-width: calc(var(--spacing) * 72); --sidebar-width-icon: 3rem; --header-height: calc(var(--spacing) * 12);"
>
	<Sidebar.Root collapsible="icon" variant="inset">
		<Sidebar.Header>
			<Sidebar.Menu>
				<Sidebar.MenuItem>
					<SidebarIdentity {account} />
				</Sidebar.MenuItem>
			</Sidebar.Menu>
		</Sidebar.Header>
		<Sidebar.Content>
			<Sidebar.Group>
				<Sidebar.GroupLabel>Workspace</Sidebar.GroupLabel>
				<Sidebar.Menu>
					<SidebarNavigation />
				</Sidebar.Menu>
			</Sidebar.Group>
		</Sidebar.Content>
		<Sidebar.Footer>
			<Sidebar.Menu>
				<Sidebar.MenuItem>
					<UserMenu {account} />
				</Sidebar.MenuItem>
			</Sidebar.Menu>
			<Sidebar.Menu>
				<Sidebar.MenuItem>
					<Sidebar.MenuButton tooltipContent="Log out" onclick={logout}>
						<LogOutIcon class="size-4" />
						<span>Log out</span>
					</Sidebar.MenuButton>
				</Sidebar.MenuItem>
			</Sidebar.Menu>
		</Sidebar.Footer>
		<Sidebar.Rail />
	</Sidebar.Root>
	<Sidebar.Inset class="min-w-0">
		<AppHeader {title} />
		<div class="min-w-0 flex-1 px-4 py-6 lg:px-6">
			{@render children()}
		</div>
	</Sidebar.Inset>
</Sidebar.Provider>
