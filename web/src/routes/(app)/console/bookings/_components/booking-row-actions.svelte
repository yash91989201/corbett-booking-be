<script lang="ts">
	import { goto } from '$app/navigation';
	import EllipsisIcon from '@lucide/svelte/icons/ellipsis';
	import FlaskConicalIcon from '@lucide/svelte/icons/flask-conical';
	import PencilIcon from '@lucide/svelte/icons/pencil';
	import Trash2Icon from '@lucide/svelte/icons/trash-2';
	import UserPlusIcon from '@lucide/svelte/icons/user-plus';
	import { Button } from '#lib/components/ui/button/index.js';
	import * as DropdownMenu from '#lib/components/ui/dropdown-menu/index.js';
	import type { BookingSummary } from '#lib/types.js';

	let {
		booking,
		disabled,
		onReassign,
		onDelete,
		onCreateTest
	}: {
		booking: BookingSummary;
		disabled: boolean;
		onReassign: (booking: BookingSummary) => void;
		onDelete: (booking: BookingSummary) => void;
		onCreateTest: (booking: BookingSummary) => void;
	} = $props();
</script>

{#if booking.status === 'CREATED'}
	<div class="flex items-center justify-end gap-1">
		<Button
			variant="ghost"
			size="icon-sm"
			aria-label={`Edit ${booking.name}`}
			title="Edit"
			{disabled}
			onclick={() =>
				goto(`/console/bookings/${encodeURIComponent(booking.id)}/edit`)}
		>
			<PencilIcon />
		</Button>
		<DropdownMenu.Root>
			<DropdownMenu.Trigger>
				{#snippet child({ props })}
					<Button
						{...props}
						variant="ghost"
						size="icon-sm"
						aria-label={`Actions for ${booking.name}`}
						{disabled}
					>
						<EllipsisIcon />
					</Button>
				{/snippet}
			</DropdownMenu.Trigger>
			<DropdownMenu.Content align="end" class="w-44">
				{#if booking.kind === 'REAL'}
					<DropdownMenu.Item
						{disabled}
						onSelect={() => onCreateTest(booking)}
					>
						<FlaskConicalIcon />
						Create test booking
					</DropdownMenu.Item>
				{/if}
				<DropdownMenu.Item
					{disabled}
					onSelect={() => onReassign(booking)}
				>
					<UserPlusIcon />
					Reassign
				</DropdownMenu.Item>
				<DropdownMenu.Item
					variant="destructive"
					{disabled}
					onSelect={() => onDelete(booking)}
				>
					<Trash2Icon />
					Delete
				</DropdownMenu.Item>
			</DropdownMenu.Content>
		</DropdownMenu.Root>
	</div>
{/if}
