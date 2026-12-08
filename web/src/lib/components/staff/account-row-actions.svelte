<script lang="ts">
	import EllipsisIcon from '@lucide/svelte/icons/ellipsis';
	import PencilIcon from '@lucide/svelte/icons/pencil';
	import Trash2Icon from '@lucide/svelte/icons/trash-2';
	import { Button } from '#lib/components/ui/button/index.js';
	import * as DropdownMenu from '#lib/components/ui/dropdown-menu/index.js';
	import type { StaffAccount } from '#lib/types.js';

	let {
		account,
		disabled,
		onEdit,
		onDelete
	}: {
		account: StaffAccount;
		disabled: boolean;
		onEdit: (account: StaffAccount) => void;
		onDelete: (account: StaffAccount) => void;
	} = $props();
</script>

<DropdownMenu.Root>
	<DropdownMenu.Trigger>
		{#snippet child({ props })}
			<Button
				{...props}
				variant="ghost"
				size="icon-sm"
				aria-label={`Actions for ${account.name}`}
				{disabled}
			>
				<EllipsisIcon />
			</Button>
		{/snippet}
	</DropdownMenu.Trigger>
	<DropdownMenu.Content align="end" class="w-40">
		<DropdownMenu.Item onSelect={() => onEdit(account)} {disabled}>
			<PencilIcon />
			Edit
		</DropdownMenu.Item>
		<DropdownMenu.Item variant="destructive" onSelect={() => onDelete(account)} {disabled}>
			<Trash2Icon />
			Delete
		</DropdownMenu.Item>
	</DropdownMenu.Content>
</DropdownMenu.Root>
