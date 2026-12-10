<script lang="ts">
  import {
    createMutation,
    createQuery,
    useQueryClient,
  } from "@tanstack/svelte-query";
  import { goto } from "$app/navigation";
  import EllipsisIcon from "@lucide/svelte/icons/ellipsis";
  import PencilIcon from "@lucide/svelte/icons/pencil";
  import PlusIcon from "@lucide/svelte/icons/plus";
  import RefreshCwIcon from "@lucide/svelte/icons/refresh-cw";
  import Trash2Icon from "@lucide/svelte/icons/trash-2";
  import UserPlusIcon from "@lucide/svelte/icons/user-plus";
  import { api, ApiError } from "#lib/api.js";
  import { formatIndiaDayTime } from "#lib/format.js";
  import { notifyError, notifyFailure, notifySuccess } from "#lib/notify.js";
  import { bookingsQueryKey, staffQueryKey } from "#lib/query.js";
  import { session } from "#lib/session.svelte.js";
  import type {
    BookingList,
    BookingSummary,
    List,
    StaffAccount,
  } from "#lib/types.js";
  import SelectionCheckbox from "#lib/components/staff/selection-checkbox.svelte";
  import BookingStatusBadge from "#lib/components/bookings/booking-status-badge.svelte";
  import * as AlertDialog from "#lib/components/ui/alert-dialog/index.js";
  import { Button } from "#lib/components/ui/button/index.js";
  import * as Card from "#lib/components/ui/card/index.js";
  import * as Dialog from "#lib/components/ui/dialog/index.js";
  import * as DropdownMenu from "#lib/components/ui/dropdown-menu/index.js";
  import * as Empty from "#lib/components/ui/empty/index.js";
  import * as Select from "#lib/components/ui/select/index.js";
  import * as Table from "#lib/components/ui/table/index.js";

  const queryClient = useQueryClient();
  const accountId = $derived(session.account?.user.id ?? "");

  let cursor = $state<string | null>(null);
  let previousCursors = $state<(string | null)[]>([]);

  const listKey = $derived([...bookingsQueryKey("admin", accountId), cursor]);
  const agentsKey = $derived(staffQueryKey("agent", accountId));

  const bookings = createQuery(() => ({
    queryKey: listKey,
    queryFn: ({ signal }) =>
      api.get<BookingList>("/api/v1/bookings", {
        signal,
        query: { limit: 25, cursor: cursor ?? undefined },
      }),
    enabled: accountId !== "",
  }));

  const agents = createQuery(() => ({
    queryKey: agentsKey,
    queryFn: ({ signal }) =>
      api.get<List<StaffAccount>>("/api/v1/agents", { signal }),
    enabled: accountId !== "",
  }));

  // A denied or expired request rechecks the session instead of leaving
  // protected rows under a stale identity.
  $effect(() => {
    for (const error of [bookings.error, agents.error]) {
      if (
        error instanceof ApiError &&
        (error.status === 401 || error.status === 403)
      ) {
        session.refresh().catch(() => {
          // The next load reports the failure.
        });
        break;
      }
    }
  });

  const items = $derived(bookings.data?.items ?? []);
  const nextCursor = $derived(bookings.data?.next_cursor ?? null);
  const agentList = $derived(agents.data?.items ?? []);
  const agentNames = $derived(
    new Map(agentList.map((agent) => [agent.id, agent.name])),
  );
  const eligible = $derived(
    items.filter((booking) => booking.status === "CREATED"),
  );

  let selectedIds = $state<string[]>([]);
  let reassignTargets = $state<BookingSummary[]>([]);
  let reassignOpen = $state(false);
  let targetAgentId = $state("");
  let deleteTargets = $state<BookingSummary[]>([]);
  let deleteOpen = $state(false);
  let failures = $state<{ id: string; name: string; reason: string }[]>([]);

  // Selection covers only the current cursor page.
  $effect(() => {
    void cursor;
    selectedIds = [];
  });

  const selected = $derived(
    items.filter((booking) => selectedIds.includes(booking.id)),
  );
  const allSelected = $derived(
    eligible.length > 0 &&
      eligible.every((booking) => selectedIds.includes(booking.id)),
  );
  const someSelected = $derived(selected.length > 0 && !allSelected);

  const reassign = createMutation(() => ({
    mutationFn: async (input: {
      targets: BookingSummary[];
      agentId: string;
    }) => {
      const results = await Promise.allSettled(
        input.targets.map((booking) =>
          api.patch(`/api/v1/bookings/${encodeURIComponent(booking.id)}`, {
            body: {
              agent_id: input.agentId,
              expected_revision: booking.config_revision ?? 0,
            },
          }),
        ),
      );
      return { targets: input.targets, agentId: input.agentId, results };
    },
    onSuccess: async ({ targets, agentId, results }) => {
      await finishBatch(targets, results, (failed) => {
        if (failed.length === 0) {
          notifySuccess(
            targets.length === 1 ? "Booking reassigned" : "Bookings reassigned",
            targets.length === 1
              ? `${targets[0]?.name} is now assigned to ${agentNames.get(agentId) ?? "the agent"}.`
              : `${targets.length} bookings are now assigned to ${agentNames.get(agentId) ?? "the agent"}.`,
          );
          return;
        }
        notifyError(
          "Some bookings were not reassigned",
          failed
            .map((failure) => `${failure.name}: ${failure.reason}`)
            .join(" "),
        );
      });
    },
    onError: (cause) => report(cause, "Bookings could not be reassigned"),
  }));

  const remove = createMutation(() => ({
    mutationFn: async (targets: BookingSummary[]) => {
      const results = await Promise.allSettled(
        targets.map((booking) =>
          api.delete(`/api/v1/bookings/${encodeURIComponent(booking.id)}`),
        ),
      );
      return { targets, results };
    },
    onSuccess: async ({ targets, results }) => {
      await finishBatch(targets, results, (failed) => {
        if (failed.length === 0) {
          notifySuccess(
            targets.length === 1 ? "Booking deleted" : "Bookings deleted",
            targets.length === 1
              ? `${targets[0]?.name} is gone.`
              : `${targets.length} bookings are gone.`,
          );
          return;
        }
        notifyError(
          "Some bookings were not deleted",
          failed
            .map((failure) => `${failure.name}: ${failure.reason}`)
            .join(" "),
        );
      });
    },
    onError: (cause) => report(cause, "Bookings could not be deleted"),
  }));

  const mutating = $derived(reassign.isPending || remove.isPending);

  async function finishBatch(
    targets: BookingSummary[],
    results: PromiseSettledResult<unknown>[],
    announce: (failed: { id: string; name: string; reason: string }[]) => void,
  ) {
    const failed = targets.flatMap((booking, index) => {
      const result = results[index];
      if (result?.status === "rejected") {
        return [
          {
            id: booking.id,
            name: booking.name,
            reason: messageOf(result.reason),
          },
        ];
      }
      return [];
    });
    const failedIds = new Set(failed.map((failure) => failure.id));
    // Successful rows leave the selection; failed rows stay selected.
    selectedIds = selectedIds.filter((id) => failedIds.has(id));
    failures = failed;
    if (
      results.some(
        (result) =>
          result.status === "rejected" &&
          result.reason instanceof ApiError &&
          (result.reason.status === 401 || result.reason.status === 403),
      )
    ) {
      session.refresh().catch(() => {
        // The next load reports the failure.
      });
    }
    await queryClient.invalidateQueries({
      queryKey: bookingsQueryKey("admin", accountId),
    });
    announce(failed);
  }

  function messageOf(reason: unknown): string {
    return reason instanceof ApiError ? reason.message : "Please try again.";
  }

  function toggleSelected(id: string, checked: boolean) {
    selectedIds = checked
      ? [...selectedIds, id]
      : selectedIds.filter((selectedId) => selectedId !== id);
  }

  function toggleAll(checked: boolean) {
    selectedIds = checked ? eligible.map((booking) => booking.id) : [];
  }

  function askReassign(targets: BookingSummary[]) {
    if (mutating || targets.length === 0) {
      return;
    }
    reassignTargets = targets;
    targetAgentId = "";
    reassignOpen = true;
  }

  function confirmReassign() {
    if (targetAgentId === "" || reassignTargets.length === 0 || mutating) {
      return;
    }
    const input = { targets: reassignTargets, agentId: targetAgentId };
    reassignOpen = false;
    reassign.mutate(input);
  }

  function askDelete(targets: BookingSummary[]) {
    if (mutating || targets.length === 0) {
      return;
    }
    deleteTargets = targets;
    deleteOpen = true;
  }

  function confirmDelete() {
    if (deleteTargets.length === 0 || mutating) {
      return;
    }
    const targets = deleteTargets;
    deleteOpen = false;
    remove.mutate(targets);
  }

  function goNext() {
    if (nextCursor === null) {
      return;
    }
    previousCursors = [...previousCursors, cursor];
    cursor = nextCursor;
  }

  function goPrevious() {
    if (previousCursors.length === 0) {
      return;
    }
    cursor = previousCursors[previousCursors.length - 1] ?? null;
    previousCursors = previousCursors.slice(0, -1);
  }

  function report(cause: unknown, fallback: string) {
    if (cause instanceof ApiError && cause.status === 422) {
      notifyError(
        "Check the fields",
        Object.values(cause.fields)[0] ?? cause.message,
      );
      return;
    }
    if (
      cause instanceof ApiError &&
      (cause.status === 400 ||
        cause.status === 401 ||
        cause.status === 403 ||
        cause.status === 404 ||
        cause.status === 409)
    ) {
      notifyError(fallback, cause.message);
      return;
    }
    notifyFailure(cause, "Request failed", fallback);
  }
</script>

{#snippet rowActions(booking: BookingSummary)}
  {#if booking.status === "CREATED"}
    <div class="flex items-center justify-end gap-1">
      <Button
        variant="ghost"
        size="icon-sm"
        aria-label={`Edit ${booking.name}`}
        title="Edit"
        disabled={mutating}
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
              disabled={mutating}
            >
              <EllipsisIcon />
            </Button>
          {/snippet}
        </DropdownMenu.Trigger>
        <DropdownMenu.Content align="end" class="w-44">
          <DropdownMenu.Item
            disabled={mutating}
            onSelect={() => askReassign([booking])}
          >
            <UserPlusIcon />
            Reassign
          </DropdownMenu.Item>
          <DropdownMenu.Item
            variant="destructive"
            disabled={mutating}
            onSelect={() => askDelete([booking])}
          >
            <Trash2Icon />
            Delete
          </DropdownMenu.Item>
        </DropdownMenu.Content>
      </DropdownMenu.Root>
    </div>
  {/if}
{/snippet}

<Card.Root>
  <Card.Content class="space-y-6" aria-busy={mutating}>
    <div
      class="flex flex-col gap-4 sm:flex-row sm:flex-wrap sm:items-start sm:justify-between"
    >
      <div class="min-w-0 flex-1">
        <h1 class="text-3xl font-bold tracking-tight">Bookings</h1>
        <p class="mt-2 text-muted-foreground">
          Scan name, schedule, status and assignment. Times are Asia/Kolkata.
        </p>
      </div>
      <div class="flex shrink-0 items-center gap-2">
        <Button
          variant="outline"
          size="sm"
          onclick={() => bookings.refetch()}
          disabled={bookings.isFetching || mutating}
        >
          <RefreshCwIcon />
          {bookings.isFetching ? "Refreshing…" : "Refresh"}
        </Button>
        <Button
          size="sm"
          onclick={() => goto("/console/bookings/new")}
          disabled={mutating}
        >
          <PlusIcon />
          New booking
        </Button>
      </div>
    </div>

    <div>
      {#if bookings.isPending}
        <p class="text-sm text-muted-foreground">Loading…</p>
      {:else if bookings.isError && !bookings.data}
        <div class="flex flex-col items-start gap-3">
          <p class="text-sm text-destructive">
            {bookings.error instanceof Error
              ? bookings.error.message
              : "Bookings could not be loaded"}
          </p>
          <Button
            variant="outline"
            size="sm"
            onclick={() => bookings.refetch()}
            disabled={bookings.isFetching}
          >
            {bookings.isFetching ? "Retrying…" : "Retry"}
          </Button>
        </div>
      {:else if bookings.data}
        {#if bookings.isError}
          <div class="mb-4 flex flex-wrap items-center justify-between gap-3">
            <p class="text-sm text-destructive">
              The list could not be refreshed.
            </p>
            <Button
              variant="outline"
              size="sm"
              onclick={() => bookings.refetch()}
              disabled={bookings.isFetching}
            >
              {bookings.isFetching ? "Retrying…" : "Retry"}
            </Button>
          </div>
        {/if}
        {#if items.length === 0}
          <Empty.Root class="border">
            <Empty.Header>
              <Empty.Title>No bookings yet</Empty.Title>
              <Empty.Description
                >Create the first booking to get started.</Empty.Description
              >
            </Empty.Header>
            <Empty.Content>
              <Button size="sm" onclick={() => goto("/console/bookings/new")}>
                <PlusIcon />
                New booking
              </Button>
            </Empty.Content>
          </Empty.Root>
        {:else}
          {#if selected.length > 0}
            <div
              class="mb-3 flex flex-wrap items-center justify-between gap-3 rounded-lg border bg-muted/40 px-3 py-2"
            >
              <p class="text-sm font-medium">{selected.length} selected</p>
              <div class="flex flex-wrap items-center gap-2">
                <Button
                  variant="ghost"
                  size="sm"
                  onclick={() => (selectedIds = [])}
                  disabled={mutating}
                >
                  Clear
                </Button>
                <Button
                  variant="outline"
                  size="sm"
                  onclick={() => askReassign(selected)}
                  disabled={mutating}
                >
                  <UserPlusIcon />
                  Reassign selected
                </Button>
                <Button
                  variant="destructive"
                  size="sm"
                  onclick={() => askDelete(selected)}
                  disabled={mutating}
                >
                  <Trash2Icon />
                  Delete selected
                </Button>
              </div>
            </div>
          {/if}

          {#if failures.length > 0}
            <ul
              class="mb-3 space-y-1 rounded-lg border border-destructive/40 px-3 py-2"
            >
              {#each failures as failure (failure.id)}
                <li class="text-sm text-destructive">
                  {failure.name}: {failure.reason}
                </li>
              {/each}
            </ul>
          {/if}

          <div class="hidden overflow-hidden rounded-lg border md:block">
            <Table.Root>
              <Table.Header>
                <Table.Row>
                  <Table.Head class="w-10">
                    <SelectionCheckbox
                      checked={allSelected}
                      indeterminate={someSelected}
                      label="Select all created bookings on this page"
                      onchange={toggleAll}
                    />
                  </Table.Head>
                  <Table.Head>Name</Table.Head>
                  <Table.Head>Scheduled</Table.Head>
                  <Table.Head>Status</Table.Head>
                  <Table.Head>Agent</Table.Head>
                  <Table.Head class="text-right">Actions</Table.Head>
                </Table.Row>
              </Table.Header>
              <Table.Body>
                {#each items as booking (booking.id)}
                  <Table.Row
                    data-state={selectedIds.includes(booking.id)
                      ? "selected"
                      : undefined}
                  >
                    <Table.Cell>
                      {#if booking.status === "CREATED"}
                        <SelectionCheckbox
                          checked={selectedIds.includes(booking.id)}
                          label={`Select ${booking.name}`}
                          onchange={(checked) =>
                            toggleSelected(booking.id, checked)}
                        />
                      {/if}
                    </Table.Cell>
                    <Table.Cell>
                      <a
                        href={`/console/bookings/${encodeURIComponent(booking.id)}`}
                        class="font-medium underline-offset-4 hover:underline"
                      >
                        {booking.name}
                      </a>
                    </Table.Cell>
                    <Table.Cell
                      >{formatIndiaDayTime(booking.scheduled_at)}</Table.Cell
                    >
                    <Table.Cell
                      ><BookingStatusBadge
                        status={booking.status}
                      /></Table.Cell
                    >
                    <Table.Cell>
                      {booking.agent_id
                        ? (agentNames.get(booking.agent_id) ?? "…")
                        : "Unassigned"}
                    </Table.Cell>
                    <Table.Cell class="text-right"
                      >{@render rowActions(booking)}</Table.Cell
                    >
                  </Table.Row>
                {/each}
              </Table.Body>
            </Table.Root>
          </div>

          <ul class="space-y-3 md:hidden">
            {#each items as booking (booking.id)}
              <li class="rounded-lg border p-4">
                <div class="flex items-start justify-between gap-3">
                  <div class="flex min-w-0 items-start gap-3">
                    {#if booking.status === "CREATED"}
                      <SelectionCheckbox
                        checked={selectedIds.includes(booking.id)}
                        label={`Select ${booking.name}`}
                        onchange={(checked) =>
                          toggleSelected(booking.id, checked)}
                      />
                    {/if}
                    <div class="min-w-0">
                      <a
                        href={`/console/bookings/${encodeURIComponent(booking.id)}`}
                        class="block truncate font-medium text-primary underline-offset-4 hover:underline"
                      >
                        {booking.name}
                      </a>
                      <p class="mt-1 text-sm text-muted-foreground">
                        {formatIndiaDayTime(booking.scheduled_at)}
                      </p>
                      <p class="mt-1 text-sm text-muted-foreground">
                        {booking.agent_id
                          ? (agentNames.get(booking.agent_id) ?? "…")
                          : "Unassigned"}
                      </p>
                    </div>
                  </div>
                  <div class="flex shrink-0 items-center gap-2">
                    <BookingStatusBadge status={booking.status} />
                    {@render rowActions(booking)}
                  </div>
                </div>
              </li>
            {/each}
          </ul>

          <div class="flex flex-wrap items-center justify-between gap-3 pt-4">
            <p class="text-sm text-muted-foreground">
              {items.length} on this page
            </p>
            <div class="flex items-center gap-2">
              <Button
                variant="outline"
                size="sm"
                onclick={goPrevious}
                disabled={previousCursors.length === 0 ||
                  bookings.isFetching ||
                  mutating}
              >
                Previous
              </Button>
              <Button
                variant="outline"
                size="sm"
                onclick={goNext}
                disabled={nextCursor === null ||
                  bookings.isFetching ||
                  mutating}
              >
                Next
              </Button>
            </div>
          </div>
        {/if}
      {/if}
    </div>
  </Card.Content>
</Card.Root>

<Dialog.Root bind:open={reassignOpen}>
  <Dialog.Content class="sm:max-w-md">
    <Dialog.Header>
      <Dialog.Title>
        {reassignTargets.length === 1
          ? `Reassign ${reassignTargets[0]?.name}?`
          : `Reassign ${reassignTargets.length} bookings?`}
      </Dialog.Title>
      <Dialog.Description>
        Choose the agent who takes over
        {reassignTargets.length === 1 ? "this booking" : "these bookings"}. Each
        booking is reassigned on its own; failures stay selected.
      </Dialog.Description>
    </Dialog.Header>
    {#if agents.isPending}
      <p class="text-sm text-muted-foreground">Loading agents…</p>
    {:else if agents.isError}
      <div class="flex flex-col items-start gap-3">
        <p class="text-sm text-destructive">
          {agents.error instanceof Error
            ? agents.error.message
            : "Agents could not be loaded"}
        </p>
        <Button
          variant="outline"
          size="sm"
          onclick={() => agents.refetch()}
          disabled={agents.isFetching}
        >
          {agents.isFetching ? "Retrying…" : "Retry"}
        </Button>
      </div>
    {:else if agentList.length === 0}
      <p class="text-sm text-muted-foreground">No agents yet.</p>
    {:else}
      <Select.Root
        type="single"
        value={targetAgentId}
        onValueChange={(value) => (targetAgentId = value ?? "")}
      >
        <Select.Trigger aria-label="Target agent">
          {targetAgentId === ""
            ? "Choose an agent"
            : (agentNames.get(targetAgentId) ?? "…")}
        </Select.Trigger>
        <Select.Content>
          {#each agentList as agent (agent.id)}
            <Select.Item value={agent.id} label={agent.name}
              >{agent.name}</Select.Item
            >
          {/each}
        </Select.Content>
      </Select.Root>
    {/if}
    <Dialog.Footer>
      <Button variant="outline" onclick={() => (reassignOpen = false)}
        >Cancel</Button
      >
      <Button
        onclick={confirmReassign}
        disabled={targetAgentId === "" ||
          reassign.isPending ||
          agentList.length === 0}
      >
        {reassign.isPending ? "Reassigning…" : "Reassign"}
      </Button>
    </Dialog.Footer>
  </Dialog.Content>
</Dialog.Root>

<AlertDialog.Root bind:open={deleteOpen}>
  <AlertDialog.Content>
    <AlertDialog.Header>
      <AlertDialog.Title>
        {deleteTargets.length === 1
          ? `Delete ${deleteTargets[0]?.name}?`
          : `Delete ${deleteTargets.length} bookings?`}
      </AlertDialog.Title>
      <AlertDialog.Description>
        {#if deleteTargets.length === 1}
          {deleteTargets[0]?.name} will be removed. This cannot be undone.
        {:else}
          The selected bookings will be removed. Bookings that already started
          are kept. This cannot be undone.
        {/if}
      </AlertDialog.Description>
    </AlertDialog.Header>
    <AlertDialog.Footer>
      <AlertDialog.Cancel>Cancel</AlertDialog.Cancel>
      <AlertDialog.Action
        variant="destructive"
        onclick={confirmDelete}
        disabled={remove.isPending}
      >
        {remove.isPending ? "Deleting…" : "Delete"}
      </AlertDialog.Action>
    </AlertDialog.Footer>
  </AlertDialog.Content>
</AlertDialog.Root>
