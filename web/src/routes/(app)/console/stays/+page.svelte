<script lang="ts">
	import { tick } from 'svelte';
	import { createQuery } from '@tanstack/svelte-query';
	import ArchiveIcon from '@lucide/svelte/icons/archive';
	import Building2Icon from '@lucide/svelte/icons/building-2';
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
	import * as DropdownMenu from '#lib/components/ui/dropdown-menu/index.js';
	import { Input } from '#lib/components/ui/input/index.js';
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
	const selectedStay = $derived(stays.find((stay) => stay.id === selectedStayId) ?? null);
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

	function selectStay(id: string): void {
		if (busy || id === selectedStayId) return;
		selectedStayId = id;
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

{#snippet addStayForm()}
	<form onsubmit={addStay} class="space-y-3 p-3" novalidate>
		<div class="space-y-1.5">
			<label class="text-xs font-medium" for="new-stay-name">Stay name</label>
			<Input
				id="new-stay-name"
				name="name"
				class="h-9"
				bind:ref={newStayInput}
				bind:value={newStayName}
				oninput={() => (stayError = '')}
				placeholder="e.g. Dhikala FRH"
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
			{#if stayError}
				<p id="new-stay-error" class="text-sm text-destructive" role="alert">{stayError}</p>
			{/if}
		</div>
		<div class="flex items-center gap-2">
			<Button type="submit" size="sm" disabled={creatingStay}>
				{creatingStay ? 'Saving…' : 'Save stay'}
			</Button>
			<Button type="button" variant="ghost" size="sm" disabled={creatingStay} onclick={closeNewStay}>
				Cancel
			</Button>
		</div>
	</form>
{/snippet}

<div class="space-y-6">
	<header class="flex flex-wrap items-start justify-between gap-4">
		<div class="min-w-0 max-w-2xl">
			<h1 class="text-3xl font-bold tracking-tight">Stays</h1>
			<p class="mt-2 text-sm text-muted-foreground">
				Each stay groups its rooms. Archived stays and rooms stay visible for past bookings but
				cannot be chosen for new ones.
			</p>
		</div>
		<div class="flex shrink-0 flex-wrap items-center gap-2 self-start">
			<p
				class="mr-1 flex items-center gap-1.5 rounded-full border border-border/60 bg-card px-3 py-1 text-xs text-muted-foreground"
				aria-live="polite"
			>
				<span class="font-medium tabular-nums text-foreground">{stays.length}</span>
				{stays.length === 1 ? 'stay' : 'stays'}
				<span aria-hidden="true">·</span>
				<span class="font-medium tabular-nums text-foreground">{roomTotal}</span>
				{roomTotal === 1 ? 'room' : 'rooms'}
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
	</header>

	<div aria-busy={busy || undefined}>
		{#if list.isLoading}
			<div class="grid gap-4 lg:grid-cols-[17rem_minmax(0,1fr)]" aria-label="Loading stays">
				<div class="h-64 animate-pulse rounded-xl border border-border/60 bg-muted/30"></div>
				<div class="space-y-4">
					<div class="h-28 animate-pulse rounded-xl border border-border/60 bg-muted/30"></div>
					<div class="h-64 animate-pulse rounded-xl border border-border/60 bg-muted/30"></div>
				</div>
			</div>
		{:else if list.isError && !list.data}
			<div class="rounded-xl border border-border/60 bg-card p-6">
				<p class="text-sm text-destructive">The stays could not be loaded.</p>
				<Button class="mt-3" variant="outline" size="sm" onclick={() => void list.refetch()}>
					Retry
				</Button>
			</div>
		{:else}
			{#if list.isError}
				<div class="flex flex-wrap items-center justify-between gap-3 rounded-xl border border-destructive/30 bg-destructive/5 px-4 py-3">
					<p class="text-sm text-destructive">Showing the last loaded stays. Refresh failed.</p>
					<Button variant="outline" size="sm" onclick={() => void list.refetch()}>Retry</Button>
				</div>
			{/if}

			{#if stays.length === 0}
				<div class="rounded-xl border border-border/60 bg-card p-6">
					{#if addingStay}
						<h2 class="text-lg font-semibold">Add the first stay</h2>
						<p class="mt-1 text-sm text-muted-foreground">
							Rooms are added inside a stay after it exists.
						</p>
						<div class="mt-4 max-w-md">{@render addStayForm()}</div>
					{:else}
						<h2 class="text-lg font-semibold">No stays yet</h2>
						<p class="mt-1 max-w-md text-sm text-muted-foreground">
							Add the first stay so rooms can be assigned to bookings.
						</p>
						<Button class="mt-4" size="sm" onclick={() => void openNewStay()}>
							<PlusIcon class="size-4" />
							Add a stay
						</Button>
					{/if}
				</div>
			{:else}
				<div class="grid min-w-0 gap-4 lg:grid-cols-[17rem_minmax(0,1fr)] lg:items-start">
					<section
						class="overflow-hidden rounded-2xl border border-border/60 bg-card shadow-sm"
						aria-labelledby="stays-list-heading"
					>
						<header
							class="flex items-center justify-between gap-2 border-b border-border/50 bg-muted/25 px-4 py-3"
						>
							<h2
								id="stays-list-heading"
								class="text-[11px] font-semibold tracking-wide text-muted-foreground uppercase"
							>
								Stays
							</h2>
							<span
								class="rounded-full bg-secondary/70 px-2 py-0.5 text-[11px] font-medium tabular-nums text-muted-foreground"
								>{stays.length}</span
							>
						</header>
						<nav class="space-y-1 p-2" aria-label="Stays">
							{#each stays as stay (stay.id)}
								{@const selected = selectedStayId === stay.id}
								<button
									type="button"
									onclick={() => selectStay(stay.id)}
									disabled={busy}
									aria-current={selected ? 'true' : undefined}
									class="group relative flex w-full flex-col gap-1 rounded-lg border px-2.5 py-2 text-left outline-none transition-colors before:absolute before:inset-y-2 before:left-0 before:w-0.5 before:rounded-full focus-visible:ring-2 focus-visible:ring-ring/40 disabled:pointer-events-none disabled:opacity-50 {selected
										? 'border-primary/40 bg-primary/10 before:bg-primary'
										: 'border-transparent hover:bg-muted/40'}"
								>
									<span class="flex w-full items-center justify-between gap-2">
										<span class="flex min-w-0 items-center gap-2">
											<Building2Icon
												class="size-4 shrink-0 {selected
													? 'text-primary'
													: 'text-muted-foreground'}"
												aria-hidden="true"
											/>
											<span
												class="truncate text-sm font-medium {stay.archived_at
													? 'text-muted-foreground'
													: ''}"
											>
												{stay.name}
											</span>
										</span>
										{#if stay.archived_at}
											<Badge variant="outline" class="shrink-0 font-normal">Archived</Badge>
										{/if}
									</span>
									<span class="pl-6 text-xs text-muted-foreground">
										{stay.rooms.length}
										{stay.rooms.length === 1 ? 'room' : 'rooms'}
									</span>
								</button>
							{/each}
						</nav>
						{#if addingStay}
							<div class="border-t border-border/60">{@render addStayForm()}</div>
						{:else}
							<div class="border-t border-border/60 p-1.5">
								<Button
									type="button"
									variant="ghost"
									size="sm"
									class="w-full justify-start text-muted-foreground"
									disabled={busy}
									onclick={() => void openNewStay()}
								>
									<PlusIcon class="size-4" />
									Add stay
								</Button>
							</div>
						{/if}
					</section>

					<div class="min-w-0 space-y-4">
						{#if selectedStay}
							<section
								class="overflow-hidden rounded-2xl border border-t-2 border-border/60 border-t-primary/40 bg-card shadow-sm"
								aria-labelledby="selected-stay-heading"
							>
								{#if rename?.kind === 'stay' && rename.stayId === selectedStay.id}
									<form onsubmit={submitRename} class="space-y-3 p-5" novalidate>
										<label class="text-sm font-medium" for={`rename-stay-${selectedStay.id}`}>
											Stay name
										</label>
										<div class="flex max-w-lg flex-col gap-2 sm:flex-row sm:items-start">
											<div class="min-w-0 flex-1">
												<Input
													id={`rename-stay-${selectedStay.id}`}
													name="name"
													bind:ref={renameInput}
													bind:value={rename.value}
													required
													disabled={rename.saving}
													aria-invalid={rename.error ? 'true' : undefined}
													aria-describedby={rename.error
														? `rename-stay-error-${selectedStay.id}`
														: undefined}
													onkeydown={(event) => {
														if (event.key === 'Escape') {
															event.preventDefault();
															cancelRename();
														}
													}}
												/>
												{#if rename.error}
													<p
														id={`rename-stay-error-${selectedStay.id}`}
														class="mt-1.5 text-sm text-destructive"
														role="alert"
													>
														{rename.error}
													</p>
												{/if}
											</div>
											<div class="flex shrink-0 items-center gap-1">
												<Button type="submit" disabled={rename.saving}>
													{rename.saving ? 'Saving…' : 'Save'}
												</Button>
												<Button
													type="button"
													variant="ghost"
													disabled={rename.saving}
													onclick={cancelRename}
												>
													Cancel
												</Button>
											</div>
										</div>
									</form>
								{:else}
									<header class="flex flex-wrap items-start justify-between gap-3 p-5 sm:p-6">
										<div class="min-w-0">
											<p
												class="flex items-center gap-2 text-[11px] font-semibold tracking-wide text-muted-foreground uppercase"
											>
												<span class="size-1.5 rounded-full bg-primary" aria-hidden="true"></span>
												Stay
											</p>
											<div class="mt-1.5 flex flex-wrap items-center gap-2">
												<h2 id="selected-stay-heading" class="truncate text-2xl font-semibold">
													{selectedStay.name}
												</h2>
												{#if selectedStay.archived_at}
													<Badge variant="secondary" class="font-normal">Archived</Badge>
												{/if}
											</div>
											<p class="mt-2 flex flex-wrap items-center gap-2">
												<span
													class="rounded-full bg-secondary/60 px-2.5 py-0.5 text-xs font-medium text-foreground"
												>
													{selectedStay.rooms.length}
													{selectedStay.rooms.length === 1 ? 'room' : 'rooms'}
												</span>
												{#if selectedStay.archived_at}
													<span class="text-xs text-muted-foreground">
														Unavailable for new bookings
													</span>
												{/if}
											</p>
										</div>
										<div class="flex shrink-0 items-center gap-1">
											<Button
												id={`stay-rename-${selectedStay.id}`}
												type="button"
												variant="ghost"
												size="sm"
												class="text-muted-foreground"
												disabled={busy || addingRoomFor === selectedStay.id}
												onclick={() => void startRename('stay', selectedStay)}
											>
												<PencilIcon class="size-3.5" />
												Rename
											</Button>
											{#if !selectedStay.archived_at}
												<Button
													type="button"
													variant="ghost"
													size="icon-sm"
													class="text-muted-foreground hover:text-destructive"
													aria-label={`Archive ${selectedStay.name}`}
													title="Archive stay"
													disabled={busy || addingRoomFor === selectedStay.id}
													onclick={() => askArchive('stay', selectedStay)}
												>
													<ArchiveIcon />
												</Button>
											{/if}
										</div>
									</header>
								{/if}
							</section>

							<section
								class="overflow-hidden rounded-2xl border border-border/50 bg-card shadow-sm"
								aria-labelledby="rooms-heading"
							>
								<header
									class="flex flex-wrap items-center justify-between gap-2 border-b border-border/50 bg-muted/15 px-5 py-3.5"
								>
									<div class="flex items-start gap-3">
										<span
											class="grid size-8 shrink-0 place-items-center rounded-lg bg-primary/10 text-primary"
											aria-hidden="true"
										>
											<DoorOpenIcon class="size-4" />
										</span>
										<div>
											<h3 id="rooms-heading" class="text-sm font-semibold">Rooms</h3>
											<p class="mt-0.5 text-xs text-muted-foreground">
												Rooms available under {selectedStay.name}.
											</p>
										</div>
									</div>
									{#if !selectedStay.archived_at && addingRoomFor !== selectedStay.id}
										<Button
											id={`add-room-${selectedStay.id}`}
											type="button"
											variant="outline"
											size="sm"
											disabled={busy}
											onclick={() => void openAddRoom(selectedStay.id)}
										>
											<PlusIcon class="size-4" />
											Add room
										</Button>
									{/if}
								</header>

								{#if selectedStay.rooms.length > 0}
									<ul class="space-y-1 p-2">
										{#each selectedStay.rooms as room (room.id)}
											<li
												class="flex min-h-14 items-center justify-between gap-3 rounded-lg border border-transparent px-2.5 py-2 transition-colors hover:border-border/60 hover:bg-muted/20"
											>
												{#if rename?.kind === 'room' && rename.roomId === room.id}
													<form
														onsubmit={submitRename}
														class="flex min-w-0 flex-1 items-center gap-1.5"
														novalidate
													>
														<label class="sr-only" for={`rename-room-${room.id}`}>
															Room name
														</label>
														<Input
															id={`rename-room-${room.id}`}
															name="name"
															class="h-9 max-w-xs flex-1"
															bind:ref={renameInput}
															bind:value={rename.value}
															required
															disabled={rename.saving}
															aria-invalid={rename.error ? 'true' : undefined}
															aria-describedby={rename.error
																? `rename-room-error-${selectedStay.id}`
																: undefined}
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
															aria-label="Cancel rename"
															title="Cancel"
															disabled={rename.saving}
															onclick={cancelRename}
														>
															<XIcon class="size-4" />
														</Button>
													</form>
												{:else}
													<div class="flex min-w-0 items-center gap-3">
														<span
															class="grid size-8 shrink-0 place-items-center rounded-lg bg-muted/60"
															aria-hidden="true"
														>
															<DoorOpenIcon class="size-4" />
														</span>
														<div class="min-w-0">
															<p
																class="truncate text-sm font-medium {room.archived_at
																	? 'text-muted-foreground'
																	: ''}"
															>
																{room.name}
															</p>
															{#if room.archived_at}
																<p class="text-xs text-muted-foreground">
																	Archived · unavailable for new bookings
																</p>
															{/if}
														</div>
													</div>
													<div class="flex shrink-0 items-center gap-1.5">
														{#if room.archived_at}
															<Badge variant="outline" class="font-normal">Archived</Badge>
														{/if}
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
																	onSelect={() => void startRename('room', selectedStay, room)}
																>
																	<PencilIcon />
																	Rename
																</DropdownMenu.Item>
																{#if !selectedStay.archived_at && !room.archived_at}
																	<DropdownMenu.Item
																		variant="destructive"
																		disabled={busy}
																		onSelect={() => askArchive('room', selectedStay, room)}
																	>
																		<ArchiveIcon />
																		Archive
																	</DropdownMenu.Item>
																{/if}
															</DropdownMenu.Content>
														</DropdownMenu.Root>
													</div>
												{/if}
											</li>
										{/each}
									</ul>
									{#if rename?.kind === 'room' && rename.stayId === selectedStay.id && rename.error}
										<p
											id={`rename-room-error-${selectedStay.id}`}
											class="px-4 pb-3 text-sm text-destructive"
											role="alert"
										>
											{rename.error}
										</p>
									{/if}
								{:else}
									<div class="flex flex-col items-center justify-center gap-2 px-5 py-10 text-center">
										<span
											class="grid size-10 place-items-center rounded-full bg-muted/50 text-muted-foreground"
											aria-hidden="true"
										>
											<DoorOpenIcon class="size-4" />
										</span>
										<p class="text-sm font-medium">No rooms yet</p>
										<p class="text-xs text-muted-foreground">
											Add the first room to this stay.
										</p>
									</div>
								{/if}

								{#if addingRoomFor === selectedStay.id}
									<div class="border-t border-border/50 bg-muted/10 p-4">
										<p class="text-sm font-medium">New room in {selectedStay.name}</p>
										<p class="mt-0.5 text-xs text-muted-foreground">
											It becomes available in the booking room picker.
										</p>
										<form
											onsubmit={(event) => addRoom(event, selectedStay)}
											class="mt-3 flex max-w-lg flex-col gap-2 sm:flex-row sm:items-start"
											novalidate
										>
											<div class="min-w-0 flex-1">
												<label class="sr-only" for={`new-room-name-${selectedStay.id}`}>
													Room name for {selectedStay.name}
												</label>
												<Input
													id={`new-room-name-${selectedStay.id}`}
													name="name"
													bind:ref={roomInput}
													value={roomNames[selectedStay.id] ?? ''}
													oninput={(event) => {
														roomNames = {
															...roomNames,
															[selectedStay.id]: event.currentTarget.value
														};
														roomErrors = { ...roomErrors, [selectedStay.id]: '' };
													}}
													placeholder="Room name"
													autocomplete="off"
													required
													disabled={creatingRoomFor === selectedStay.id}
													aria-invalid={roomErrors[selectedStay.id] ? 'true' : undefined}
													aria-describedby={roomErrors[selectedStay.id]
														? `new-room-error-${selectedStay.id}`
														: undefined}
													onkeydown={(event) => {
														if (event.key === 'Escape') {
															event.preventDefault();
															void closeAddRoom();
														}
													}}
												/>
												{#if roomErrors[selectedStay.id]}
													<p
														id={`new-room-error-${selectedStay.id}`}
														class="mt-1.5 text-sm text-destructive"
													>
														{roomErrors[selectedStay.id]}
													</p>
												{/if}
											</div>
											<div class="flex items-center gap-1">
												<Button type="submit" disabled={creatingRoomFor === selectedStay.id}>
													{creatingRoomFor === selectedStay.id ? 'Adding…' : 'Add room'}
												</Button>
												<Button
													type="button"
													variant="ghost"
													disabled={creatingRoomFor === selectedStay.id}
													onclick={() => void closeAddRoom()}
												>
													Cancel
												</Button>
											</div>
										</form>
									</div>
								{/if}
							</section>
						{/if}
					</div>
				</div>
			{/if}
		{/if}
	</div>
</div>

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
