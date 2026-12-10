<script lang="ts">
	import MessageCircleQuestionMarkIcon from '@lucide/svelte/icons/message-circle-question-mark';
	import type { Snippet } from 'svelte';
	import * as Sidebar from '#lib/components/ui/sidebar/index.js';
	import type { Account } from '#lib/types.js';
	import AppHeader from './app-header.svelte';
	import SidebarIdentity from './sidebar-identity.svelte';
	import SidebarNavigation from './sidebar-navigation.svelte';
	import UserMenu from './user-menu.svelte';

	let {
		account,
		supportEmail,
		title,
		children
	}: { account: Account; supportEmail?: string; title: string; children: Snippet } = $props();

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
				{#if supportEmail}
					<Sidebar.MenuItem>
						<Sidebar.MenuButton size="sm" tooltipContent="Support">
							{#snippet child({ props })}
								<a href="mailto:{supportEmail}" {...props}>
									<MessageCircleQuestionMarkIcon class="size-4" />
									<span>Support</span>
								</a>
							{/snippet}
						</Sidebar.MenuButton>
					</Sidebar.MenuItem>
				{/if}
			</Sidebar.Menu>
			<Sidebar.Separator class="group-data-[collapsible=icon]:mx-0! group-data-[collapsible=icon]:w-8! group-data-[collapsible=icon]:self-start!" />
			<Sidebar.Menu>
				<Sidebar.MenuItem>
					<UserMenu {account} />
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
