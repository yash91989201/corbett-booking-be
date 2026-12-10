<script lang="ts">
  import {
    createMutation,
    createQuery,
    useQueryClient,
  } from "@tanstack/svelte-query";
  import {
    columnFilteringFeature,
    createFilteredRowModel,
    createSortedRowModel,
    createTable,
    filterFn_equalsString,
    filterFn_includesString,
    FlexRender,
    globalFilteringFeature,
    renderComponent,
    rowSortingFeature,
    sortFn_alphanumeric,
    sortFn_datetime,
    tableFeatures,
    type ColumnDef,
  } from "@tanstack/svelte-table";
  import ArrowDownIcon from "@lucide/svelte/icons/arrow-down";
  import ArrowUpIcon from "@lucide/svelte/icons/arrow-up";
  import ArrowUpDownIcon from "@lucide/svelte/icons/arrow-up-down";
  import PlusIcon from "@lucide/svelte/icons/plus";
  import RefreshCwIcon from "@lucide/svelte/icons/refresh-cw";
  import SearchIcon from "@lucide/svelte/icons/search";
  import Trash2Icon from "@lucide/svelte/icons/trash-2";
  import UserPlusIcon from "@lucide/svelte/icons/user-plus";
  import XIcon from "@lucide/svelte/icons/x";
  import { goto } from "$app/navigation";
  import { api, ApiError } from "#lib/api.js";
  import { formatIndiaDayTime } from "#lib/format.js";
  import { notifyError, notifyFailure, notifySuccess } from "#lib/notify.js";
  import { bookingsQueryKey, staffQueryKey } from "#lib/query.js";
  import { session } from "#lib/session.svelte.js";
  import type {
    BookingList,
    BookingStatus,
    BookingSummary,
    List,
    StaffAccount,
  } from "#lib/types.js";
  import SelectionCheckbox from "#lib/components/staff/selection-checkbox.svelte";
  import BookingStatusBadge from "#lib/components/bookings/booking-status-badge.svelte";
  import * as AlertDialog from "#lib/components/ui/alert-dialog/index.js";
  import { Button } from "#lib/components/ui/button/index.js";
  import { ButtonGroup } from "#lib/components/ui/button-group/index.js";
  import * as Card from "#lib/components/ui/card/index.js";
  import * as Dialog from "#lib/components/ui/dialog/index.js";
  import * as Empty from "#lib/components/ui/empty/index.js";
  import * as InputGroup from "#lib/components/ui/input-group/index.js";
  import * as Select from "#lib/components/ui/select/index.js";
  import * as Table from "#lib/components/ui/table/index.js";
  import { bookingStatusLabels } from "#lib/booking.js";
  import BookingNameLink from "./_components/booking-name-link.svelte";
  import BookingRowActions from "./_components/booking-row-actions.svelte";
  import BookingTestDialog from "./_components/booking-test-dialog.svelte";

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

  let selectedIds = $state<string[]>([]);
  let reassignTargets = $state<BookingSummary[]>([]);
  let reassignOpen = $state(false);
  let testTarget = $state<BookingSummary | null>(null);
  let testOpen = $state(false);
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

  function askCreateTest(booking: BookingSummary) {
    if (mutating) {
      return;
    }
    testTarget = booking;
    testOpen = true;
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

  // Table state is client-side over the current cursor page.
  // shortcut: sorting and filtering apply to the loaded page only; move them
  // to the list query once the dataset outgrows one page.
  const features = tableFeatures({
    columnFilteringFeature,
    globalFilteringFeature,
    rowSortingFeature,
    filteredRowModel: createFilteredRowModel(),
    sortedRowModel: createSortedRowModel(),
    filterFns: {
      equalsString: filterFn_equalsString,
      includesString: filterFn_includesString,
    },
    sortFns: { alphanumeric: sortFn_alphanumeric, datetime: sortFn_datetime },
  });

  const columnTitles: Record<string, string> = {
    name: "Name",
    scheduled_at: "Scheduled",
    status: "Status",
    agent: "Agent",
    actions: "Actions",
  };

  function agentNameOf(booking: BookingSummary): string {
    return booking.agent_id
      ? (agentNames.get(booking.agent_id) ?? "…")
      : "Unassigned";
  }

  const columns = $derived.by<ColumnDef<typeof features, BookingSummary>[]>(
    () => [
      {
        accessorKey: "name",
        header: "Name",
        cell: (info) =>
          renderComponent(BookingNameLink, { booking: info.row.original }),
      },
      {
        id: "scheduled_at",
        accessorFn: (booking) => booking.scheduled_at,
        header: "Scheduled",
        sortFn: "datetime",
        enableGlobalFilter: false,
        cell: (info) => formatIndiaDayTime(info.row.original.scheduled_at),
      },
      {
        id: "status",
        accessorFn: (booking) => bookingStatusLabels[booking.status],
        header: "Status",
        filterFn: "equalsString",
        enableGlobalFilter: false,
        cell: (info) =>
          renderComponent(BookingStatusBadge, {
            status: info.row.original.status,
          }),
      },
      {
        id: "agent",
        accessorFn: agentNameOf,
        header: "Agent",
        filterFn: "equalsString",
        cell: (info) => agentNameOf(info.row.original),
      },
      {
        id: "actions",
        header: "Actions",
        enableSorting: false,
        enableGlobalFilter: false,
        cell: (info) =>
          renderComponent(BookingRowActions, {
            booking: info.row.original,
            disabled: mutating,
            onReassign: (booking) => askReassign([booking]),
            onCreateTest: (booking) => askCreateTest(booking),
            onDelete: (booking) => askDelete([booking]),
          }),
      },
    ],
  );

  const table = createTable({
    features,
    get columns() {
      return columns;
    },
    get data() {
      return items;
    },
    globalFilterFn: "includesString",
  });

  const rows = $derived(table.getRowModel().rows);
  const eligible = $derived(
    rows
      .map((row) => row.original)
      .filter((booking) => booking.status === "CREATED"),
  );
  const allSelected = $derived(
    eligible.length > 0 &&
      eligible.every((booking) => selectedIds.includes(booking.id)),
  );
  const someSelected = $derived(selected.length > 0 && !allSelected);

  const columnFilters = $derived(table.atoms.columnFilters.get());
  const search = $derived(table.atoms.globalFilter.get() ?? "");
  const statusFilter = $derived(
    (columnFilters.find((filter) => filter.id === "status")?.value as
      | string
      | undefined) ?? "all",
  );
  const agentFilter = $derived(
    (columnFilters.find((filter) => filter.id === "agent")?.value as
      | string
      | undefined) ?? "all",
  );
  const filtered = $derived(search !== "" || columnFilters.length > 0);

  function setColumnFilter(columnId: string, value: string) {
    table.getColumn(columnId)?.setFilterValue(value === "all" ? undefined : value);
  }

  function clearFilters() {
    table.resetColumnFilters();
    table.resetGlobalFilter();
  }
</script>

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
          <div class="mb-4 flex flex-col gap-2 lg:flex-row lg:items-center">
            <InputGroup.Root class="lg:max-w-xs">
              <InputGroup.Addon>
                <SearchIcon />
              </InputGroup.Addon>
              <InputGroup.Input
                type="search"
                value={search}
                placeholder="Search name or agent"
                aria-label="Search bookings"
                oninput={(event) =>
                  table.setGlobalFilter(event.currentTarget.value)}
              />
            </InputGroup.Root>
            <div class="flex flex-wrap items-center gap-2">
              <Select.Root
                type="single"
                value={statusFilter}
                onValueChange={(value) =>
                  value && setColumnFilter("status", value)}
              >
                <Select.Trigger size="sm" aria-label="Filter by status">
                  {statusFilter === "all"
                    ? "All statuses"
                    : bookingStatusLabels[statusFilter as BookingStatus]}
                </Select.Trigger>
                <Select.Content>
                  <Select.Item value="all" label="All statuses"
                    >All statuses</Select.Item
                  >
                  {#each Object.entries(bookingStatusLabels) as [
                    value,
                    label,
                  ] (value)}
                    <Select.Item {value} label={label}>{label}</Select.Item>
                  {/each}
                </Select.Content>
              </Select.Root>
              <Select.Root
                type="single"
                value={agentFilter}
                onValueChange={(value) =>
                  value && setColumnFilter("agent", value)}
              >
                <Select.Trigger size="sm" aria-label="Filter by agent">
                  {agentFilter === "all" ? "All agents" : agentFilter}
                </Select.Trigger>
                <Select.Content>
                  <Select.Item value="all" label="All agents"
                    >All agents</Select.Item
                  >
                  {#each agentList as agent (agent.id)}
                    <Select.Item value={agent.name} label={agent.name}
                      >{agent.name}</Select.Item
                    >
                  {/each}
                  {#if items.some((booking) => booking.agent_id === null)}
                    <Select.Item value="Unassigned" label="Unassigned"
                      >Unassigned</Select.Item
                    >
                  {/if}
                </Select.Content>
              </Select.Root>
              {#if filtered}
                <Button variant="ghost" size="sm" onclick={clearFilters}>
                  Clear filters
                </Button>
              {/if}
            </div>
            {#if selected.length > 0}
              <div class="flex flex-wrap items-center gap-2 lg:ml-auto">
                <ButtonGroup aria-label="Selected bookings">
                  <Button
                    variant="outline"
                    size="icon-sm"
                    aria-label="Clear selection"
                    title="Clear selection"
                    onclick={() => (selectedIds = [])}
                    disabled={mutating}
                  >
                    <XIcon />
                  </Button>
                  <Button
                    variant="outline"
                    size="sm"
                    onclick={() => askReassign(selected)}
                    disabled={mutating}
                  >
                    <UserPlusIcon />
                    Reassign
                  </Button>
                  <Button
                    variant="outline"
                    size="icon-sm"
                    class="text-destructive hover:bg-destructive/10 hover:text-destructive dark:hover:bg-destructive/20"
                    aria-label="Delete selected"
                    title="Delete selected"
                    onclick={() => askDelete(selected)}
                    disabled={mutating}
                  >
                    <Trash2Icon />
                  </Button>
                </ButtonGroup>
              </div>
            {/if}
          </div>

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

          {#if rows.length === 0}
            <Empty.Root class="border">
              <Empty.Header>
                <Empty.Title>No bookings match</Empty.Title>
                <Empty.Description>
                  Clear the search or filters to see every booking on this
                  page.
                </Empty.Description>
              </Empty.Header>
              <Empty.Content>
                <Button variant="outline" size="sm" onclick={clearFilters}>
                  Clear filters
                </Button>
              </Empty.Content>
            </Empty.Root>
          {:else}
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
                    {#each table.getHeaderGroups() as headerGroup (headerGroup.id)}
                      {#each headerGroup.headers as header (header.id)}
                        {#if !header.isPlaceholder}
                          <Table.Head
                            class={header.column.id === "actions"
                              ? "text-right"
                              : undefined}
                          >
                            {#if header.column.getCanSort()}
                              <Button
                                variant="ghost"
                                size="sm"
                                class="-ml-3 h-8"
                                aria-label={`Sort by ${columnTitles[header.column.id] ?? header.column.id}`}
                                onclick={header.column.getToggleSortingHandler()}
                              >
                                {columnTitles[header.column.id] ??
                                  header.column.id}
                                {#if header.column.getIsSorted() === "asc"}
                                  <ArrowUpIcon />
                                {:else if header.column.getIsSorted() ===
                                  "desc"}
                                  <ArrowDownIcon />
                                {:else}
                                  <ArrowUpDownIcon class="opacity-50" />
                                {/if}
                              </Button>
                            {:else}
                              <FlexRender {header} />
                            {/if}
                          </Table.Head>
                        {/if}
                      {/each}
                    {/each}
                  </Table.Row>
                </Table.Header>
                <Table.Body>
                  {#each rows as row (row.id)}
                    <Table.Row
                      data-state={selectedIds.includes(row.original.id)
                        ? "selected"
                        : undefined}
                    >
                      <Table.Cell>
                        {#if row.original.status === "CREATED"}
                          <SelectionCheckbox
                            checked={selectedIds.includes(row.original.id)}
                            label={`Select ${row.original.name}`}
                            onchange={(checked) =>
                              toggleSelected(row.original.id, checked)}
                          />
                        {/if}
                      </Table.Cell>
                      {#each row.getAllCells() as cell (cell.id)}
                        <Table.Cell
                          class={cell.column.id === "actions"
                            ? "text-right"
                            : undefined}
                        >
                          <FlexRender {cell} />
                        </Table.Cell>
                      {/each}
                    </Table.Row>
                  {/each}
                </Table.Body>
              </Table.Root>
            </div>

            <ul class="space-y-3 md:hidden">
              {#each rows as row (row.id)}
                {@const booking = row.original}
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
                        <BookingNameLink
                          {booking}
                          class="block truncate text-primary"
                        />
                        <p
                          class="mt-1 flex flex-wrap items-center gap-2 text-sm text-muted-foreground"
                        >
                          {formatIndiaDayTime(booking.scheduled_at)}
                          <BookingStatusBadge status={booking.status} />
                        </p>
                        <p class="mt-1 text-sm text-muted-foreground">
                          {agentNameOf(booking)}
                        </p>
                      </div>
                    </div>
                    <div class="flex shrink-0 items-center gap-2">
                      <BookingRowActions
                        {booking}
                        disabled={mutating}
                        onReassign={(target) => askReassign([target])}
                        onDelete={(target) => askDelete([target])}
                        onCreateTest={(target) => askCreateTest(target)}
                      />
                    </div>
                  </div>
                </li>
              {/each}
            </ul>
          {/if}

          <div class="flex flex-wrap items-center justify-between gap-3 pt-4">
            <p class="text-sm text-muted-foreground">
              {#if selected.length > 0}
                {selected.length} of {rows.length} selected
              {:else if filtered}
                {rows.length} of {items.length} on this page
              {:else}
                {items.length} on this page
              {/if}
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

<BookingTestDialog
  booking={testTarget}
  agents={agentList}
  bind:open={testOpen}
  onCreated={async (id) => {
    await queryClient.invalidateQueries({
      queryKey: bookingsQueryKey("admin", accountId),
    });
    await goto(`/console/bookings/${encodeURIComponent(id)}`);
  }}
/>
