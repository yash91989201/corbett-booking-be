<script lang="ts">
	import { session } from '#lib/session.svelte.js';
	import * as Card from '#lib/components/ui/card/index.js';
</script>

<div class="space-y-6">
	<div>
		<h1 class="text-3xl font-bold tracking-tight">Dashboard</h1>
		<p class="mt-2 text-muted-foreground">Your staff account and WhatsApp number.</p>
	</div>
	{#if session.account}
		<Card.Root>
			<Card.Header>
				<Card.Title>{session.account.user.name}</Card.Title>
				<Card.Description>{session.account.user.email}</Card.Description>
			</Card.Header>
			<Card.Content class="space-y-3 text-sm">
				<div class="flex items-center justify-between border-b pb-3">
					<span class="text-muted-foreground">WhatsApp number</span>
					<span>{session.account.user.whatsapp_number ?? 'Not set'}</span>
				</div>
				<div class="flex items-center justify-between">
					<span class="text-muted-foreground">Password</span>
					<span>{session.account.user.must_change_password ? 'Temporary' : 'Set'}</span>
				</div>
			</Card.Content>
		</Card.Root>
	{/if}
</div>
