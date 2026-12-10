<script lang="ts">
	import { afterNavigate } from '$app/navigation';
	import { page } from '$app/state';
	import ChevronRightIcon from '@lucide/svelte/icons/chevron-right';
	import { Separator } from '#lib/components/ui/separator/index.js';
	import * as Sidebar from '#lib/components/ui/sidebar/index.js';
	import { breadcrumbsFor, navItems } from '#lib/navigation.js';
	import { session } from '#lib/session.svelte.js';
	import ThemeSwitcher from './theme-switcher.svelte';

	let { title }: { title: string } = $props();

	const sidebar = Sidebar.useSidebar();
	const crumbs = $derived(breadcrumbsFor(page.url.pathname, title, navItems(session.account?.user.role)));
	afterNavigate(() => sidebar.setOpenMobile(false));
</script>

<header
	class="flex h-(--header-height) shrink-0 items-center gap-2 border-b transition-[width,height] ease-linear group-has-data-[collapsible=icon]/sidebar-wrapper:h-(--header-height)"
>
	<div class="flex w-full min-w-0 items-center gap-1 px-4 lg:gap-2 lg:px-6">
		<Sidebar.Trigger class="-ml-1" />
		<Separator orientation="vertical" class="mx-2 h-4 data-vertical:self-auto" />
		<nav aria-label="Breadcrumb" class="min-w-0 flex-1">
			<ol class="flex min-w-0 items-center gap-1.5 text-sm">
				{#each crumbs as crumb, index (crumb.label)}
					<li class="flex min-w-0 items-center gap-1.5">
						{#if index > 0}
							<ChevronRightIcon class="size-3.5 shrink-0 text-muted-foreground" aria-hidden="true" />
						{/if}
						{#if crumb.href}
							<a
								href={crumb.href}
								class="truncate text-muted-foreground transition-colors hover:text-foreground"
							>
								{crumb.label}
							</a>
						{:else}
							<span class="truncate font-medium text-foreground" aria-current="page">
								{crumb.label}
							</span>
						{/if}
					</li>
				{/each}
			</ol>
		</nav>
		<div class="ml-auto flex shrink-0 items-center gap-2">
			<ThemeSwitcher />
		</div>
	</div>
</header>
