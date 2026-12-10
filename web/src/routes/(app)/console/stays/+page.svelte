<script lang="ts">
	import { tick } from 'svelte';
	import { createQuery } from '@tanstack/svelte-query';
	import ArchiveIcon from '@lucide/svelte/icons/archive';
	import DoorOpenIcon from '@lucide/svelte/icons/door-open';
	import CheckIcon from '@lucide/svelte/icons/check';
	import EllipsisIcon from '@lucide/svelte/icons/ellipsis';
	import PencilIcon from '@lucide/svelte/icons/pencil';
	import PlusIcon from '@lucide/svelte/icons/plus';
	import RefreshCwIcon from '@lucide/svelte/icons/refresh-cw';
	import XIcon from '@lucide/svelte/icons/x';
	import { api, ApiError } from '#lib/api.js';
	import { notifyFailure, notifySuccess } from '#lib/notify.js';
	import { staysQueryKey } from '#lib/query.js';
	import { session } from '#lib/session.svelte.js';
	import * as AlertDialog from '#lib/components/ui/alert-dialog/index.js';
	import { Badge } from '#lib/components/ui/badge/index.js';
	import { Button } from '#lib/components/ui/button/index.js';
	import * as Card from '#lib/components/ui/card/index.js';
	import * as DropdownMenu from '#lib/components/ui/dropdown-menu/index.js';
	import * as Empty from '#lib/components/ui/empty/index.js';
	import { Input } from '#lib/components/ui/input/index.js';
	import * as Tabs from '#lib/components/ui/tabs/index.js';
	import type { CatalogList, CatalogRoomResponse, CatalogStayResponse, Room, Stay } from '#lib/types.js';

	const accountId = $derived(session.account?.user.id ?? '');
	const queryKey = $derived(staysQueryKey(accountId));

	const list = createQuery(() => ({
		queryKey,
		queryFn: ({ signal }) => api.get<CatalogList>('/api/v1/stays', { signal }),
		enabled: accountId !== ''
	}));

	// A denied or expired list request rechecks the session instead of leaving
	// protected rows under a stale identity.
	$effect(() => {
		const error = list.error;
		if (error instanceof ApiError && (error.status === 401 || error.status === 403)) {
			session.refresh().catch(() => {
				// The next load reports the failure.
			});
		}
	});

	const stays = $derived(list.data?.items ?? []);
	const roomTotal = $derived(stays.reduce((total, stay) => total + stay.rooms.length, 0));
	let selectedStayId = $state('');
	$effect(() => {
		// Keep a just-created stay selected while its list refresh lands.
		if (creatingStay) return;
		if (stays.length > 0 && !stays.some((stay) => stay.id === selectedStayId)) {
			selectedStayId = stays[0].id;
		}
	});

	let addingStay = $state(false);
	let newStayName = $state('');
	let newStayInput = $state<HTMLInputElement | null>(null);
	let stayError = $state('');
	let creatingStay = $state(false);
	let roomNames = $state<Record<string, string>>({});
	let roomErrors = $state<Record<string, string>>({});
	let roomInput = $state<HTMLInputElement | null>(null);
	let addingRoomFor = $state<string | null>(null);
	let creatingRoomFor = $state<string | null>(null);
	let rename = $state<{
		kind: 'stay' | 'room';
		stayId: string;
		roomId?: string;
		value: string;
		error: string;
		saving: boolean;
	} | null>(null);
	let renameInput = $state<HTMLInputElement | null>(null);
	let archiveTarget = $state<{ kind: 'stay' | 'room'; stay: Stay; room?: Room } | null>(null);
	let archiveOpen = $state(false);
	let archiving = $state(false);

	const busy = $derived(archiving || creatingStay || creatingRoomFor !== null || rename?.saving === true);

	function catalogFieldError(cause: unknown): string | null {
		if (!(cause instanceof ApiError)) return null;
		if (cause.fields.name) return cause.fields.name;
		if (cause.code === 'duplicate_stay_name') return 'A stay with this name already exists.';
		if (cause.code === 'duplicate_room_name') return 'A room with this name already exists in this stay.';
		return null;
	}

	function onTabChange(): void {
		if (busy) return;
		rename = null;
		addingRoomFor = null;
	}

	async function openNewStay(): Promise<void> {
		if (busy) return;
		addingStay = true;
		stayError = '';
		await tick();
		newStayInput?.focus();
	}

	function closeNewStay(): void {
		if (creatingStay) return;
		addingStay = false;
		stayError = '';
	}

	async function addStay(event: SubmitEvent): Promise<void> {
		event.preventDefault();
		if (creatingStay) return;
		const name = newStayName.trim();
		if (name === '') {
			stayError = 'Enter the stay name.';
			return;
		}
		creatingStay = true;
		stayError = '';
		try {
			const answer = await api.post<CatalogStayResponse>('/api/v1/stays', { body: { name } });
			newStayName = '';
			addingStay = false;
			selectedStayId = answer.stay.id;
			await list.refetch();
			notifySuccess('Stay added', `${name} is now available for bookings.`);
		} catch (cause) {
			stayError = catalogFieldError(cause) ?? '';
			if (stayError === '') {
				notifyFailure(cause, 'Stay could not be added');
			}
		} finally {
			creatingStay = false;
		}
	}

	async function openAddRoom(stayID: string): Promise<void> {
		addingRoomFor = stayID;
		await tick();
		roomInput?.focus();
	}

	async function closeAddRoom(): Promise<void> {
		const stayID = addingRoomFor;
		addingRoomFor = null;
		await tick();
		if (stayID) document.getElementById(`add-room-${stayID}`)?.focus();
	}

	async function focusRenameTrigger(current: NonNullable<typeof rename>): Promise<void> {
		await tick();
		if (current.kind === 'stay') {
			document.getElementById(`stay-rename-${current.stayId}`)?.focus();
		} else if (current.roomId) {
			document.getElementById(`room-actions-${current.roomId}`)?.focus();
		}
	}

	async function addRoom(event: SubmitEvent, stay: Stay): Promise<void> {
		event.preventDefault();
		if (creatingRoomFor !== null) return;
		const name = (roomNames[stay.id] ?? '').trim();
		if (name === '') {
			roomErrors = { ...roomErrors, [stay.id]: 'Enter the room name.' };
			return;
		}
		creatingRoomFor = stay.id;
		roomErrors = { ...roomErrors, [stay.id]: '' };
		try {
			await api.post<CatalogRoomResponse>(`/api/v1/stays/${encodeURIComponent(stay.id)}/rooms`, {
				body: { name }
			});
			roomNames = { ...roomNames, [stay.id]: '' };
			addingRoomFor = null;
			await list.refetch();
			await tick();
			document.getElementById(`add-room-${stay.id}`)?.focus();
			notifySuccess('Room added', `${name} was added to ${stay.name}.`);
		} catch (cause) {
			const message = catalogFieldError(cause) ?? (cause instanceof ApiError ? cause.fields.stay_id : undefined);
			if (message) {
				roomErrors = { ...roomErrors, [stay.id]: message };
			} else {
				notifyFailure(cause, 'Room could not be added');
			}
		} finally {
			creatingRoomFor = null;
		}
	}

	async function startRename(kind: 'stay' | 'room', stay: Stay, room?: Room): Promise<void> {
		if (busy) return;
		rename = {
			kind,
			stayId: stay.id,
			roomId: room?.id,
			value: kind === 'stay' ? stay.name : (room?.name ?? ''),
			error: '',
			saving: false
		};
		await tick();
		renameInput?.focus();
		renameInput?.select();
	}

	async function cancelRename(): Promise<void> {
		const current = rename;
		if (!current || current.saving) return;
		rename = null;
		await focusRenameTrigger(current);
	}

	async function submitRename(event: SubmitEvent): Promise<void> {
		event.preventDefault();
		const current = rename;
		if (!current || current.saving) return;
		const name = current.value.trim();
		if (name === '') {
			rename = { ...current, error: 'Enter a name.' };
			return;
		}
		rename = { ...current, saving: true, error: '' };
		try {
			if (current.kind === 'stay') {
				await api.patch<CatalogStayResponse>(`/api/v1/stays/${encodeURIComponent(current.stayId)}`, {
					body: { name }
				});
			} else if (current.roomId) {
				await api.patch<CatalogRoomResponse>(
					`/api/v1/stays/${encodeURIComponent(current.stayId)}/rooms/${encodeURIComponent(current.roomId)}`,
					{ body: { name } }
				);
			}
			rename = null;
			await list.refetch();
			await focusRenameTrigger(current);
			notifySuccess(current.kind === 'stay' ? 'Stay renamed' : 'Room renamed', `Now called ${name}.`);
		} catch (cause) {
			const message = catalogFieldError(cause) ?? (cause instanceof ApiError ? cause.fields.name : undefined);
			rename = { ...current, saving: false, error: message ?? '' };
			if (!message) {
				notifyFailure(cause, current.kind === 'stay' ? 'Stay could not be renamed' : 'Room could not be renamed');
			}
		}
	}

	function askArchive(kind: 'stay' | 'room', stay: Stay, room?: Room): void {
		if (archiving) return;
		archiveTarget = { kind, stay, room };
		archiveOpen = true;
	}

	async function confirmArchive(): Promise<void> {
		const target = archiveTarget;
		if (!target || archiving) return;
		archiveTarget = null;
		archiveOpen = false;
		archiving = true;
		try {
			if (target.kind === 'stay') {
				await api.post(`/api/v1/stays/${encodeURIComponent(target.stay.id)}/archive`);
				await list.refetch();
				notifySuccess('Stay archived', `${target.stay.name} is archived.`);
			} else if (target.room) {
				await api.post(
					`/api/v1/stays/${encodeURIComponent(target.stay.id)}/rooms/${encodeURIComponent(target.room.id)}/archive`
				);
				await list.refetch();
				notifySuccess('Room archived', `${target.room.name} is archived.`);
			}
		} catch (cause) {
			notifyFailure(cause, target.kind === 'stay' ? 'Stay could not be archived' : 'Room could not be archived');
		} finally {
			archiving = false;
		}
	}
</script>

{#snippet addStayControl()}
	{#if addingStay}
		<form onsubmit={addStay} class="flex shrink-0 items-center gap-1" novalidate>
			<label class="sr-only" for="new-stay-name">Stay name</label>
			<Input
				id="new-stay-name"
				name="name"
				class="h-8 w-40 rounded-full px-3 text-sm sm:w-52"
				bind:ref={newStayInput}
				bind:value={newStayName}
				oninput={() => (stayError = '')}
				placeholder="Stay name"
				autocomplete="off"
				required
				disabled={creatingStay}
				aria-invalid={stayError ? 'true' : undefined}
				aria-describedby={stayError ? 'new-stay-error' : undefined}
				onkeydown={(event) => {
					if (event.key === 'Escape') {
						event.preventDefault();
						closeNewStay();
					}
				}}
			/>
			<Button
				type="submit"
				size="icon-sm"
				class="rounded-full"
				aria-label="Save stay"
				title="Save"
				disabled={creatingStay}
			>
				<CheckIcon class="size-4" />
			</Button>
			<Button
				type="button"
				variant="ghost"
				size="icon-sm"
				class="rounded-full"
				aria-label="Cancel adding stay"
				title="Cancel"
				disabled={creatingStay}
				onclick={closeNewStay}
			>
				<XIcon class="size-4" />
			</Button>
		</form>
	{:else}
		<Button
			type="button"
			variant="outline"
			size="icon-sm"
			class="shrink-0 rounded-full"
			aria-label="Add stay"
			title="Add stay"
			disabled={busy}
			onclick={() => void openNewStay()}
		>
			<PlusIcon />
		</Button>
	{/if}
{/snippet}

<Card.Root>
	<Card.Content class="space-y-5">
		<div class="flex flex-col gap-4 sm:flex-row sm:items-start sm:justify-between">
			<div class="min-w-0 max-w-2xl">
				<h1 class="text-3xl font-bold tracking-tight">Stays</h1>
				<p class="mt-2 text-muted-foreground">
					Pick a stay to manage its rooms. Archived options stay visible for past bookings but
					cannot be chosen for new ones.
				</p>
			</div>
			<div class="flex shrink-0 items-center gap-1 self-start sm:self-auto">
				<p class="mr-1 text-sm text-muted-foreground" aria-live="polite">
					{stays.length} {stays.length === 1 ? 'stay' : 'stays'}
					<span aria-hidden="true">·</span>
					{roomTotal} {roomTotal === 1 ? 'room' : 'rooms'}
				</p>
				<Button
					type="button"
					variant="ghost"
					size="icon"
					class="text-muted-foreground"
					aria-label="Refresh stays"
					title="Refresh"
					disabled={list.isFetching || busy}
					onclick={() => void list.refetch()}
				>
					<RefreshCwIcon class={list.isFetching ? 'animate-spin' : undefined} />
				</Button>
			</div>
		</div>

		<div aria-busy={busy || undefined}>
			{#if list.isLoading}
				<div class="space-y-5" aria-label="Loading stays">
					<div class="flex gap-2">
						{#each [0, 1, 2] as index (index)}
							<div class="h-8 w-32 animate-pulse rounded-full bg-muted/60"></div>
						{/each}
					</div>
					<div class="space-y-3 border-t border-border/60 pt-5">
						<div class="h-6 w-52 animate-pulse rounded bg-muted"></div>
						<div class="h-10 w-full animate-pulse rounded-lg bg-muted/50"></div>
						<div class="h-10 w-full animate-pulse rounded-lg bg-muted/50"></div>
					</div>
				</div>
			{:else if list.isError && !list.data}
				<div class="flex flex-col items-start gap-3">
					<p class="text-sm text-destructive">The stays could not be loaded.</p>
					<Button variant="outline" size="sm" onclick={() => void list.refetch()}>Retry</Button>
				</div>
			{:else}
				{#if list.isError}
					<div class="mb-4 flex flex-wrap items-center justify-between gap-3">
						<p class="text-sm text-destructive">Showing the last loaded stays. Refresh failed.</p>
						<Button variant="outline" size="sm" onclick={() => void list.refetch()}>Retry</Button>
					</div>
				{/if}

				{#if stays.length === 0}
					<div class="flex items-center gap-2 border-b border-border/60 pb-3">
						{@render addStayControl()}
					</div>
					{#if stayError}
						<p id="new-stay-error" class="mt-2 text-sm text-destructive" role="alert">{stayError}</p>
					{/if}
					<Empty.Root class="mt-4 border">
						<Empty.Header>
							<Empty.Title>No stays yet</Empty.Title>
							<Empty.Description>
								Add the first stay so rooms can be assigned to bookings.
							</Empty.Description>
						</Empty.Header>
						<Empty.Content>
							<Button size="sm" onclick={() => void openNewStay()}>
								<PlusIcon />
								Add a stay
							</Button>
						</Empty.Content>
					</Empty.Root>
				{:else}
					<Tabs.Root bind:value={selectedStayId} onValueChange={onTabChange} class="gap-0">
						<div
							class="flex items-center gap-2 border-b border-border/60 pb-3 {addingStay
								? 'flex-wrap'
								: ''}"
						>
							<Tabs.List
								aria-label="Stays"
								class="h-auto w-auto min-w-0 items-center justify-start gap-1.5 overflow-x-auto rounded-none bg-transparent p-0"
							>
								{#each stays as stay (stay.id)}
									<Tabs.Trigger
										value={stay.id}
										disabled={busy}
										class="h-8 flex-none gap-1.5 rounded-full border border-border/70 bg-secondary/30 px-3 text-sm font-medium text-foreground hover:bg-secondary/60 data-active:border-primary data-active:bg-primary data-active:text-primary-foreground dark:data-active:border-primary dark:data-active:bg-primary dark:data-active:text-primary-foreground
											{stay.archived_at && selectedStayId !== stay.id
											? 'border-dashed text-muted-foreground'
											: ''}"
									>
										<span class="max-w-48 truncate">{stay.name}</span>
										{#if stay.archived_at}
											<span class="text-[11px] font-normal opacity-80">Archived</span>
										{:else}
											<span class="flex items-center gap-1 text-xs font-normal opacity-70 tabular-nums">
												<span aria-hidden="true">·</span>
												{stay.rooms.length}
												<span class="sr-only">rooms</span>
											</span>
										{/if}
									</Tabs.Trigger>
								{/each}
							</Tabs.List>
							{@render addStayControl()}
						</div>
						{#if stayError}
							<p id="new-stay-error" class="mt-2 text-sm text-destructive" role="alert">{stayError}</p>
						{/if}

						{#each stays as stay (stay.id)}
							<Tabs.Content value={stay.id} class="pt-4">
								{#if rename?.kind === 'stay' && rename.stayId === stay.id}
									<form
										onsubmit={submitRename}
										class="flex flex-col gap-2 sm:max-w-lg sm:flex-row sm:items-start"
										novalidate
									>
										<div class="min-w-0 flex-1">
											<label class="sr-only" for={`rename-stay-${stay.id}`}>Stay name</label>
											<Input
												id={`rename-stay-${stay.id}`}
												name="name"
												bind:ref={renameInput}
												bind:value={rename.value}
												required
												disabled={rename.saving}
												aria-invalid={rename.error ? 'true' : undefined}
												aria-describedby={rename.error ? `rename-stay-error-${stay.id}` : undefined}
												onkeydown={(event) => {
													if (event.key === 'Escape') {
														event.preventDefault();
														cancelRename();
													}
												}}
											/>
											{#if rename.error}
												<p id={`rename-stay-error-${stay.id}`} class="mt-1.5 text-sm text-destructive" role="alert">
													{rename.error}
												</p>
											{/if}
										</div>
										<div class="flex shrink-0 items-center gap-1">
											<Button type="submit" disabled={rename.saving}>
												{rename.saving ? 'Saving…' : 'Save'}
											</Button>
											<Button type="button" variant="ghost" disabled={rename.saving} onclick={cancelRename}>
												Cancel
											</Button>
										</div>
									</form>
								{:else}
									<div class="flex flex-wrap items-start justify-between gap-x-4 gap-y-2">
										<div class="min-w-0">
											<div class="flex flex-wrap items-center gap-2">
												<h2 class="truncate text-xl font-semibold">{stay.name}</h2>
												{#if stay.archived_at}
													<Badge variant="secondary" class="font-normal">Archived</Badge>
												{/if}
											</div>
											<p class="mt-0.5 text-sm text-muted-foreground">
												{stay.rooms.length}
												{stay.rooms.length === 1 ? 'room' : 'rooms'}
												{#if stay.archived_at}
													<span aria-hidden="true">·</span> unavailable for new bookings
												{/if}
											</p>
										</div>
										<div class="flex shrink-0 items-center gap-1">
											<Button
												id={`stay-rename-${stay.id}`}
												type="button"
												variant="ghost"
												size="sm"
												class="text-muted-foreground"
												disabled={busy || addingRoomFor === stay.id}
												onclick={() => void startRename('stay', stay)}
											>
												<PencilIcon class="size-3.5" />
												Rename
											</Button>
											{#if !stay.archived_at && addingRoomFor !== stay.id}
												<Button
													id={`add-room-${stay.id}`}
													type="button"
													variant="outline"
													size="sm"
													disabled={busy}
													onclick={() => void openAddRoom(stay.id)}
												>
													<PlusIcon />
													Add room
												</Button>
											{/if}
											{#if !stay.archived_at}
												<Button
													type="button"
													variant="ghost"
													size="icon-sm"
													class="text-muted-foreground hover:text-destructive"
													aria-label={`Archive ${stay.name}`}
													title="Archive"
													disabled={busy || addingRoomFor === stay.id}
													onclick={() => askArchive('stay', stay)}
												>
													<ArchiveIcon />
												</Button>
											{/if}
										</div>
									</div>
								{/if}

								{#if stay.rooms.length > 0}
									<ul class="mt-4 divide-y divide-border/60 border-t border-border/60">
										{#each stay.rooms as room (room.id)}
											<li class="flex min-h-11 items-center justify-between gap-3 py-1.5">
												{#if rename?.kind === 'room' && rename.roomId === room.id}
													<form
														onsubmit={submitRename}
														class="flex min-w-0 flex-1 items-center gap-1.5"
														novalidate
													>
														<label class="sr-only" for={`rename-room-${room.id}`}>Room name</label>
														<Input
															id={`rename-room-${room.id}`}
															name="name"
															class="h-8 max-w-xs flex-1 rounded-full px-3 text-sm"
															bind:ref={renameInput}
															bind:value={rename.value}
															required
															disabled={rename.saving}
															aria-invalid={rename.error ? 'true' : undefined}
															aria-describedby={rename.error ? `rename-room-error-${stay.id}` : undefined}
															onkeydown={(event) => {
																if (event.key === 'Escape') {
																	event.preventDefault();
																	cancelRename();
																}
															}}
														/>
														<Button
															type="submit"
															size="icon-sm"
															class="rounded-full"
															aria-label="Save room name"
															title="Save"
															disabled={rename.saving}
														>
															<CheckIcon class="size-4" />
														</Button>
														<Button
															type="button"
															variant="ghost"
															size="icon-sm"
															class="rounded-full"
															aria-label="Cancel rename"
															title="Cancel"
															disabled={rename.saving}
															onclick={cancelRename}
														>
															<XIcon class="size-4" />
														</Button>
													</form>
												{:else}
													<span class="flex min-w-0 items-center gap-2">
														<DoorOpenIcon class="size-4 shrink-0 text-muted-foreground" aria-hidden="true" />
														<span class="truncate text-sm {room.archived_at ? 'text-muted-foreground' : ''}">
															{room.name}
														</span>
														{#if room.archived_at}
															<Badge variant="outline" class="shrink-0 font-normal">Archived</Badge>
														{/if}
													</span>
													<DropdownMenu.Root>
														<DropdownMenu.Trigger>
															{#snippet child({ props })}
																<Button
																	{...props}
																	id={`room-actions-${room.id}`}
																	type="button"
																	variant="ghost"
																	size="icon-sm"
																	class="shrink-0 text-muted-foreground"
																	aria-label={`Actions for ${room.name}`}
																	disabled={busy}
																>
																	<EllipsisIcon />
																</Button>
															{/snippet}
														</DropdownMenu.Trigger>
														<DropdownMenu.Content align="end" class="w-40">
															<DropdownMenu.Item
																disabled={busy}
																onSelect={() => void startRename('room', stay, room)}
															>
																<PencilIcon />
																Rename
															</DropdownMenu.Item>
															{#if !stay.archived_at && !room.archived_at}
																<DropdownMenu.Item
																	variant="destructive"
																	disabled={busy}
																	onSelect={() => askArchive('room', stay, room)}
																>
																	<ArchiveIcon />
																	Archive
																</DropdownMenu.Item>
															{/if}
														</DropdownMenu.Content>
													</DropdownMenu.Root>
												{/if}
											</li>
										{/each}
									</ul>
									{#if rename?.kind === 'room' && rename.stayId === stay.id && rename.error}
										<p id={`rename-room-error-${stay.id}`} class="mt-1.5 text-sm text-destructive" role="alert">
											{rename.error}
										</p>
									{/if}
								{:else if addingRoomFor !== stay.id}
									<p class="mt-4 border-t border-border/60 pt-4 text-sm text-muted-foreground">
										No rooms yet. Use Add room to create the first one.
									</p>
								{/if}

								{#if addingRoomFor === stay.id}
									<div class="mt-4 rounded-xl border border-dashed border-border/70 bg-muted/20 p-3.5">
										<p class="text-sm font-medium">Add a room to {stay.name}</p>
										<p class="mt-0.5 text-xs text-muted-foreground">
											It becomes available in the booking room picker.
										</p>
										<form
											onsubmit={(event) => addRoom(event, stay)}
											class="mt-2.5 flex flex-col gap-2 sm:flex-row sm:items-start"
											novalidate
										>
											<div class="min-w-0 flex-1 sm:max-w-xs">
												<label class="sr-only" for={`new-room-name-${stay.id}`}>
													Room name for {stay.name}
												</label>
												<Input
													id={`new-room-name-${stay.id}`}
													name="name"
													bind:ref={roomInput}
													value={roomNames[stay.id] ?? ''}
													oninput={(event) => {
														roomNames = { ...roomNames, [stay.id]: event.currentTarget.value };
														roomErrors = { ...roomErrors, [stay.id]: '' };
													}}
													placeholder="Room name"
													autocomplete="off"
													required
													disabled={creatingRoomFor === stay.id}
													aria-invalid={roomErrors[stay.id] ? 'true' : undefined}
													aria-describedby={roomErrors[stay.id] ? `new-room-error-${stay.id}` : undefined}
													onkeydown={(event) => {
														if (event.key === 'Escape') {
															event.preventDefault();
															void closeAddRoom();
														}
													}}
												/>
												{#if roomErrors[stay.id]}
													<p id={`new-room-error-${stay.id}`} class="mt-1.5 text-sm text-destructive">
														{roomErrors[stay.id]}
													</p>
												{/if}
											</div>
											<div class="flex items-center gap-1">
												<Button type="submit" disabled={creatingRoomFor === stay.id}>
													{creatingRoomFor === stay.id ? 'Adding…' : 'Add room'}
												</Button>
												<Button
													type="button"
													variant="ghost"
													disabled={creatingRoomFor === stay.id}
													onclick={() => void closeAddRoom()}
												>
													Cancel
												</Button>
											</div>
										</form>
									</div>
								{/if}
							</Tabs.Content>
						{/each}
					</Tabs.Root>
				{/if}
			{/if}
		</div>
	</Card.Content>
</Card.Root>

<AlertDialog.Root bind:open={archiveOpen}>
	<AlertDialog.Content>
		<AlertDialog.Header>
			<AlertDialog.Title>
				{#if archiveTarget?.kind === 'room'}
					Archive {archiveTarget.room?.name}?
				{:else}
					Archive {archiveTarget?.stay.name}?
				{/if}
			</AlertDialog.Title>
			<AlertDialog.Description>
				{#if archiveTarget?.kind === 'room'}
					This room can no longer be chosen for new bookings. Existing bookings keep it. This cannot
					be undone here.
				{:else}
					This stay and its rooms can no longer be chosen for new bookings. Existing bookings keep
					them. This cannot be undone here.
				{/if}
			</AlertDialog.Description>
		</AlertDialog.Header>
		<AlertDialog.Footer>
			<AlertDialog.Cancel>Cancel</AlertDialog.Cancel>
			<AlertDialog.Action variant="destructive" onclick={confirmArchive} disabled={archiving}>
				{archiving ? 'Archiving…' : 'Archive'}
			</AlertDialog.Action>
		</AlertDialog.Footer>
	</AlertDialog.Content>
</AlertDialog.Root>
