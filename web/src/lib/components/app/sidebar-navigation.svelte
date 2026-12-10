<script lang="ts">
	import { page } from '$app/state';
	import * as Sidebar from '#lib/components/ui/sidebar/index.js';
	import { activeHref, navItems, type NavItem } from '#lib/navigation.js';
	import { session } from '#lib/session.svelte.js';

	const items = $derived(navItems(session.account?.user.role));
	const active = $derived(activeHref(page.url.pathname, items));
</script>

{#snippet link(item: NavItem)}
	{@const Icon = item.Icon}
	<Sidebar.MenuItem>
		<Sidebar.MenuButton
			isActive={active === item.href}
			class="data-active:bg-primary/15 data-active:text-foreground"
			tooltipContent={item.label}
		>
			{#snippet child({ props })}
				<a
					href={item.href}
					{...props}
					aria-current={active === item.href ? 'page' : undefined}
				>
					<Icon class="size-4" />
					<span>{item.label}</span>
				</a>
			{/snippet}
		</Sidebar.MenuButton>
	</Sidebar.MenuItem>
{/snippet}

{#each items as item (item.href)}
	{@render link(item)}
{/each}
