<script lang="ts">
	import { Button } from '#lib/components/ui/button/index.js';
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

<Button variant="outline" size="sm" onclick={() => onEdit(account)}>Edit</Button>
<Button variant="ghost" size="sm" onclick={() => onDelete(account)} {disabled}>Delete</Button>
