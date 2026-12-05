<script lang="ts">
	import { onMount } from 'svelte';
	import { api, ApiError } from '#lib/api.js';
	import { Badge } from '#lib/components/ui/badge/index.js';
	import { Button } from '#lib/components/ui/button/index.js';
	import * as Card from '#lib/components/ui/card/index.js';
	import { Input } from '#lib/components/ui/input/index.js';
	import * as Table from '#lib/components/ui/table/index.js';
	import { notifyError, notifyFailure, notifySuccess } from '#lib/notify.js';
	import type { StaffAccount, StaffAccountAnswer } from '#lib/types.js';

	let { targetRole }: { targetRole: 'admin' | 'agent' } = $props();

	const base = $derived(targetRole === 'admin' ? '/api/v1/admins' : '/api/v1/agents');
	const label = $derived(targetRole === 'admin' ? 'Admins' : 'Agents');
	const single = $derived(targetRole === 'admin' ? 'admin' : 'agent');

	let accounts = $state<StaffAccount[]>([]);
	let loading = $state(true);
	let pending = $state(false);

	let name = $state('');
	let email = $state('');
	let password = $state('');
	let whatsapp = $state('');

	let selected = $state<StaffAccount | null>(null);
	let editName = $state('');
	let editWhatsapp = $state('');
	let editEmail = $state('');
	let editPassword = $state('');
	let resetPassword = $state('');

	onMount(() => {
		load().catch((cause) => report(cause, 'Accounts could not be loaded'));
	});

	async function load() {
		loading = true;
		accounts = (await api.get<{ items: StaffAccount[] }>(base)).items;
		loading = false;
	}

	function select(account: StaffAccount) {
		selected = account;
		editName = account.name;
		editWhatsapp = account.whatsapp_number ?? '';
		editEmail = account.email;
		editPassword = '';
		resetPassword = '';
	}

	function replace(account: StaffAccount) {
		accounts = accounts.map((item) => (item.id === account.id ? account : item));
		selected = account;
	}

	async function createAccount(event: SubmitEvent) {
		event.preventDefault();
		if (!name.trim() || !email.trim() || !password) {
			notifyError('Missing fields', 'Name, email and temporary password are required.');
			return;
		}
		pending = true;
		try {
			const answer = await api.post<StaffAccountAnswer>(base, {
				body: { name, email, password, whatsapp_number: whatsapp }
			});
			notifySuccess('Account created', 'The temporary password expires in 24 hours.');
			name = '';
			email = '';
			password = '';
			whatsapp = '';
			await load();
			select(answer.account);
		} catch (cause) {
			report(cause, 'Account could not be created');
		}
		pending = false;
	}

	async function saveProfile(event: SubmitEvent) {
		event.preventDefault();
		if (!selected) {
			return;
		}
		pending = true;
		try {
			const answer = await api.patch<StaffAccountAnswer>(`${base}/${encodeURIComponent(selected.id)}`, {
				body: { name: editName, whatsapp_number: editWhatsapp }
			});
			notifySuccess('Account updated', 'The profile changes are saved.');
			replace(answer.account);
		} catch (cause) {
			report(cause, 'Account could not be updated');
		}
		pending = false;
	}

	async function changeEmail(event: SubmitEvent) {
		event.preventDefault();
		if (!selected) {
			return;
		}
		pending = true;
		try {
			const answer = await api.patch<StaffAccountAnswer>(`${base}/${encodeURIComponent(selected.id)}`, {
				body: { email: editEmail, password: editPassword }
			});
			notifySuccess('Login email changed', 'Prior sessions and passwords no longer work.');
			editPassword = '';
			replace(answer.account);
		} catch (cause) {
			report(cause, 'Login email could not be changed');
		}
		pending = false;
	}

	async function issuePassword(event: SubmitEvent) {
		event.preventDefault();
		if (!selected) {
			return;
		}
		pending = true;
		try {
			await api.post(`${base}/${encodeURIComponent(selected.id)}/temporary-password`, {
				body: { password: resetPassword }
			});
			notifySuccess('Temporary password set', 'Prior sessions no longer work. It expires in 24 hours.');
			resetPassword = '';
			selected = { ...selected, must_change_password: true };
			replace(selected);
		} catch (cause) {
			report(cause, 'Password could not be reset');
		}
		pending = false;
	}

	async function removeAccount(account: StaffAccount) {
		if (!confirm(`Permanently delete ${account.name} (${account.email})?`)) {
			return;
		}
		pending = true;
		try {
			await api.delete(`${base}/${encodeURIComponent(account.id)}`);
			notifySuccess('Account deleted', 'The account and its sessions are gone.');
			if (selected?.id === account.id) {
				selected = null;
			}
			await load();
		} catch (cause) {
			report(cause, 'Account could not be deleted');
		}
		pending = false;
	}

	function report(cause: unknown, fallback: string) {
		if (cause instanceof ApiError && cause.status === 422) {
			notifyError('Check the fields', Object.values(cause.fields)[0] ?? cause.message);
			return;
		}
		if (cause instanceof ApiError && (cause.status === 400 || cause.status === 401 || cause.status === 403 || cause.status === 404 || cause.status === 409)) {
			notifyError(fallback, cause.message);
			return;
		}
		notifyFailure(cause, 'Request failed', fallback);
	}
</script>

<div class="space-y-6">
	<div>
		<h1 class="text-3xl font-bold tracking-tight">{label}</h1>
		<p class="mt-2 text-muted-foreground">
			Create and manage {label.toLowerCase()}. Temporary passwords expire after 24 hours.
		</p>
	</div>

	<Card.Root>
		<Card.Header>
			<Card.Title>New {single}</Card.Title>
			<Card.Description>The new account must choose a permanent password at sign-in.</Card.Description>
		</Card.Header>
		<Card.Content>
			<form class="grid gap-4 sm:grid-cols-2" onsubmit={createAccount} aria-busy={pending || undefined}>
				<label class="grid min-w-0 gap-2 text-sm">
					<span class="font-medium">Name</span>
					<Input bind:value={name} name="name" required autocomplete="off" />
				</label>
				<label class="grid min-w-0 gap-2 text-sm">
					<span class="font-medium">Email</span>
					<Input bind:value={email} name="email" type="email" required autocomplete="off" />
				</label>
				<label class="grid min-w-0 gap-2 text-sm">
					<span class="font-medium">Temporary password</span>
					<Input bind:value={password} name="password" type="password" required autocomplete="new-password" />
				</label>
				{#if targetRole === 'agent'}
					<label class="grid min-w-0 gap-2 text-sm">
						<span class="font-medium">WhatsApp number</span>
						<Input bind:value={whatsapp} name="whatsapp" placeholder="+919876543210" required />
					</label>
				{/if}
				<div class="sm:col-span-2">
					<Button type="submit" disabled={pending}>Create account</Button>
				</div>
			</form>
		</Card.Content>
	</Card.Root>

	<Card.Root>
		<Card.Header>
			<Card.Title>{label}</Card.Title>
			<Card.Description>All {label.toLowerCase()} are shared across managers.</Card.Description>
		</Card.Header>
		<Card.Content>
			{#if loading}
				<p class="text-sm text-muted-foreground">Loading…</p>
			{:else if accounts.length === 0}
				<p class="text-sm text-muted-foreground">No {label.toLowerCase()} yet.</p>
			{:else}
				<div class="overflow-x-auto rounded-lg border">
					<Table.Root>
						<Table.Header>
							<Table.Row>
								<Table.Head>Name</Table.Head>
								<Table.Head>Email</Table.Head>
								{#if targetRole === 'agent'}<Table.Head>WhatsApp</Table.Head>{/if}
								<Table.Head>Password</Table.Head>
								<Table.Head class="text-right">Actions</Table.Head>
							</Table.Row>
						</Table.Header>
						<Table.Body>
							{#each accounts as account (account.id)}
								<Table.Row>
									<Table.Cell class="font-medium">{account.name}</Table.Cell>
									<Table.Cell>{account.email}</Table.Cell>
									{#if targetRole === 'agent'}<Table.Cell>{account.whatsapp_number ?? '—'}</Table.Cell>{/if}
									<Table.Cell><Badge>{account.must_change_password ? 'Temporary' : 'Set'}</Badge></Table.Cell>
									<Table.Cell class="text-right">
										<Button variant="outline" size="sm" onclick={() => select(account)}>Edit</Button>
										<Button variant="ghost" size="sm" onclick={() => removeAccount(account)} disabled={pending}>
											Delete
										</Button>
									</Table.Cell>
								</Table.Row>
							{/each}
						</Table.Body>
					</Table.Root>
				</div>
			{/if}
		</Card.Content>
	</Card.Root>

	{#if selected}
		<Card.Root>
			<Card.Header>
				<Card.Title>{selected.name}</Card.Title>
				<Card.Description>{selected.email}</Card.Description>
			</Card.Header>
			<Card.Content class="grid gap-8 lg:grid-cols-2">
				<form class="space-y-4" onsubmit={saveProfile}>
					<h2 class="font-medium">Profile</h2>
					<label class="grid gap-2 text-sm">
						<span>Name</span>
						<Input bind:value={editName} required />
					</label>
					{#if targetRole === 'agent'}
						<label class="grid gap-2 text-sm">
							<span>WhatsApp number</span>
							<Input bind:value={editWhatsapp} required />
						</label>
					{/if}
					<Button type="submit" disabled={pending}>Save profile</Button>
				</form>

				<form class="space-y-4" onsubmit={changeEmail}>
					<h2 class="font-medium">Login email</h2>
					<p class="text-sm text-muted-foreground">
						Changing the email also replaces the password and signs the account out everywhere.
					</p>
					<label class="grid gap-2 text-sm">
						<span>New email</span>
						<Input bind:value={editEmail} type="email" required />
					</label>
					<label class="grid gap-2 text-sm">
						<span>New temporary password</span>
						<Input bind:value={editPassword} type="password" autocomplete="new-password" required />
					</label>
					<Button type="submit" disabled={pending}>Change email</Button>
				</form>

				<form class="space-y-4" onsubmit={issuePassword}>
					<h2 class="font-medium">Reset password</h2>
					<label class="grid gap-2 text-sm">
						<span>Temporary password</span>
						<Input bind:value={resetPassword} type="password" autocomplete="new-password" required />
					</label>
					<Button type="submit" disabled={pending}>Issue temporary password</Button>
				</form>

				<div class="space-y-4">
					<h2 class="font-medium">Delete account</h2>
					<p class="text-sm text-muted-foreground">Permanent. Credentials and sessions are removed.</p>
					<Button variant="destructive" onclick={() => selected && removeAccount(selected)} disabled={pending}>
						Delete account
					</Button>
				</div>
			</Card.Content>
		</Card.Root>
	{/if}
</div>
