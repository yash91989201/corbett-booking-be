<script lang="ts">
	import { untrack } from 'svelte';
	import { parseDate } from '@internationalized/date';
	import { createQuery } from '@tanstack/svelte-query';
	import CalendarClockIcon from '@lucide/svelte/icons/calendar-clock';
	import InfoIcon from '@lucide/svelte/icons/info';
	import { api, ApiError } from '#lib/api.js';
	import {
		formatIndiaDate,
		formatIndiaDateTime,
		indiaDateInput,
		indiaTimeInput,
		toIndiaTimestamp
	} from '#lib/format.js';
	import { notifyError, notifyFailure, notifySuccess } from '#lib/notify.js';
	import { bookingQueryKey } from '#lib/query.js';
	import { session } from '#lib/session.svelte.js';
	import type { BookingResponse, BookingSummary, StaffAccount } from '#lib/types.js';
	import { Button } from '#lib/components/ui/button/index.js';
	import * as Dialog from '#lib/components/ui/dialog/index.js';
	import * as Field from '#lib/components/ui/field/index.js';
	import { FormDatePicker, FormDateTimePicker } from '#lib/components/ui/form/index.js';
	import * as Select from '#lib/components/ui/select/index.js';

	let {
		open = $bindable(false),
		booking,
		agents,
		onCreated
	}: {
		open?: boolean;
		booking: BookingSummary | null;
		agents: StaffAccount[];
		onCreated: (id: string) => void;
	} = $props();

	const accountId = $derived(session.account?.user.id ?? '');
	const queryKey = $derived(
		booking ? bookingQueryKey('admin', accountId, booking.id) : (['booking', 'admin', accountId, ''] as const)
	);

	const detail = createQuery(() => ({
		queryKey,
		queryFn: ({ signal }) =>
			api.get<BookingResponse>(`/api/v1/bookings/${encodeURIComponent(booking?.id ?? '')}`, { signal }),
		enabled: open && booking !== null
	}));

	const source = $derived(detail.data?.booking ?? null);

	let scheduledDate = $state('');
	let scheduledTime = $state('');
	let checkIn = $state('');
	let checkOut = $state('');
	let agentId = $state('');
	let fieldErrors = $state<Record<string, string>>({});
	let pending = $state(false);

	let wasOpen = false;
	let seeded = false;

	// Reset the form every time the dialog opens for a (possibly new) booking.
	$effect(() => {
		if (open && !wasOpen) {
			untrack(() => {
				scheduledDate = '';
				scheduledTime = '';
				checkIn = '';
				checkOut = '';
				agentId = '';
				fieldErrors = {};
				pending = false;
			});
			seeded = false;
			wasOpen = true;
		}
		if (!open) {
			wasOpen = false;
		}
	});

	// Seed defaults once, when the source detail first loads for this open.
	$effect(() => {
		const current = source;
		if (open && current && !seeded) {
			seeded = true;
			untrack(() => {
				const previousDay = new Date(new Date(current.scheduled_at).getTime() - 86_400_000);
				scheduledDate = indiaDateInput(previousDay.toISOString());
				scheduledTime = indiaTimeInput(previousDay.toISOString());
				const nights = nightsBetween(current.details.check_in, current.details.check_out);
				checkOut = shiftDays(current.details.check_in, -1);
				checkIn = shiftDays(checkOut, -nights);
				agentId = current.agent_id ?? '';
			});
		}
	});

	function shiftDays(value: string, days: number): string {
		const date = new Date(`${value}T00:00:00Z`);
		if (Number.isNaN(date.getTime())) {
			return value;
		}
		date.setUTCDate(date.getUTCDate() + days);
		return date.toISOString().slice(0, 10);
	}

	function nightsBetween(checkIn: string, checkOut: string): number {
		const start = Date.parse(`${checkIn}T00:00:00Z`);
		const end = Date.parse(`${checkOut}T00:00:00Z`);
		if (Number.isNaN(start) || Number.isNaN(end)) {
			return 0;
		}
		return Math.max(1, Math.round((end - start) / 86_400_000));
	}

	const sourceNights = $derived(
		source ? nightsBetween(source.details.check_in, source.details.check_out) : 0
	);

	const sourceDateValue = $derived(source ? indiaDateInput(source.scheduled_at) : '');
	const scheduledMax = $derived(sourceDateValue ? parseDate(sourceDateValue) : undefined);
	const lastStayDate = $derived(source ? shiftDays(source.details.check_in, -1) : '');
	const stayMax = $derived(lastStayDate ? parseDate(lastStayDate) : undefined);

	const agentNameById = $derived(new Map(agents.map((agent) => [agent.id, agent.name])));
	const sourceAgentLabel = $derived(
		source?.agent_id ? (agentNameById.get(source.agent_id) ?? 'Source assignee') : 'Source assignee'
	);
	const selectedAgentLabel = $derived(
		agentId === '' || agentId === source?.agent_id
			? sourceAgentLabel
			: (agentNameById.get(agentId) ?? '…')
	);

	const testScheduledAt = $derived(
		scheduledDate !== '' && scheduledTime !== ''
			? toIndiaTimestamp(`${scheduledDate}T${scheduledTime}`)
			: ''
	);

	function leadLabel(minutes: number | undefined): string {
		if (minutes === undefined) return 'Not set';
		if (testScheduledAt === '') return `${minutes} minutes before test start`;
		const at = new Date(new Date(testScheduledAt).getTime() - minutes * 60_000);
		return Number.isNaN(at.getTime())
			? `${minutes} minutes before test start`
			: `${formatIndiaDateTime(at.toISOString())} (${minutes} minutes before test start)`;
	}

	const alertLeadLabel = $derived(leadLabel(source?.settings.booking_alert_minutes));
	const ensureLeadLabel = $derived(leadLabel(source?.settings.ensure_opened_minutes));
	function validate(): Record<string, string> {
		const errors: Record<string, string> = {};
		if (scheduledDate === '' || scheduledTime === '') {
			errors.scheduled_at = 'Scheduled date and time are required.';
		} else if (source) {
			const at = new Date(toIndiaTimestamp(`${scheduledDate}T${scheduledTime}`));
			const deadline = new Date(source.scheduled_at).getTime() - 30 * 60 * 1000;
			if (Number.isNaN(at.getTime()) || at.getTime() > deadline) {
				errors.scheduled_at = `Scheduled must be at least 30 minutes before the real booking (${formatIndiaDateTime(source.scheduled_at)}).`;
			}
		}
		if (checkIn === '') {
			errors.check_in = 'Check-in date is required.';
		}
		if (checkOut === '') {
			errors.check_out = 'Check-out date is required.';
		} else if (checkIn !== '' && checkOut <= checkIn) {
			errors.check_out = 'Check-out must be after check-in.';
		} else if (source && checkOut >= source.details.check_in) {
			errors.check_out = `Check-out must be before the real check-in date (${formatIndiaDate(source.details.check_in)}).`;
		}
		if (agentId === '' && !source?.agent_id) {
			errors.agent_id = 'An agent is required when the source booking has no assignee.';
		}
		return errors;
	}

	async function submit(event: SubmitEvent): Promise<void> {
		event.preventDefault();
		const current = source;
		if (!booking || !current || pending) {
			return;
		}
		const errors = validate();
		fieldErrors = errors;
		if (Object.keys(errors).length > 0) {
			return;
		}
		pending = true;
		try {
			const created = await api.post<BookingResponse>(`/api/v1/bookings/${encodeURIComponent(booking.id)}/test`, {
				body: {
					expected_revision: current.config_revision,
					scheduled_at: toIndiaTimestamp(`${scheduledDate}T${scheduledTime}`),
					check_in: checkIn,
					check_out: checkOut,
					...(agentId ? { agent_id: agentId } : {})
				}
			});
			notifySuccess('Test booking created', `${created.booking.name} is ready to run.`);
			open = false;
			onCreated(created.booking.id);
		} catch (cause) {
			if (cause instanceof ApiError && cause.status === 422) {
				fieldErrors = { ...cause.fields };
				return;
			}
			if (
				cause instanceof ApiError &&
				cause.status === 409 &&
				['test_limit_reached', 'stale_revision', 'invalid_test_source'].includes(cause.code)
			) {
				notifyError('Test booking could not be created', cause.message);
				if (cause.code === 'stale_revision') {
					await detail.refetch();
				}
				return;
			}
			notifyFailure(cause, 'Test booking could not be created');
		} finally {
			pending = false;
		}
	}
</script>

<Dialog.Root bind:open>
	<Dialog.Content class="sm:max-w-md">
		<Dialog.Header>
			<Dialog.Title>Create test{booking ? ` for ${booking.name}` : ''}</Dialog.Title>
			<Dialog.Description>
				A test copy of this booking, scheduled before it with a stay that ends before the real
				check-in. It does not affect the source booking.
			</Dialog.Description>
		</Dialog.Header>

		{#if detail.isPending}
			<p class="text-sm text-muted-foreground">Loading booking…</p>
		{:else if detail.isError || !source}
			<div class="flex flex-col items-start gap-3">
				<p class="text-sm text-destructive">
					{detail.error instanceof Error ? detail.error.message : 'Booking could not be loaded'}
				</p>
				<Button variant="outline" size="sm" onclick={() => detail.refetch()} disabled={detail.isFetching}>
					{detail.isFetching ? 'Retrying…' : 'Retry'}
				</Button>
			</div>
		{:else}
			<form class="space-y-4" novalidate onsubmit={submit} aria-busy={pending || undefined}>
				{#if fieldErrors.expected_revision}
					<p id="test-expected-revision-error" class="text-sm text-destructive">
						{fieldErrors.expected_revision}
					</p>
				{/if}

				<div class="rounded-2xl border border-border/70 bg-muted/30 p-3.5">
					<div class="flex items-center gap-2">
						<CalendarClockIcon class="size-4 text-muted-foreground" aria-hidden="true" />
						<p class="text-sm font-medium">Real booking</p>
					</div>
					<dl class="mt-3 grid grid-cols-[auto_1fr] items-baseline gap-x-4 gap-y-2">
						<dt class="text-[0.6875rem] font-medium uppercase tracking-wider text-muted-foreground">
							Scheduled
						</dt>
						<dd class="text-sm font-medium tabular-nums">
							{formatIndiaDateTime(source.scheduled_at)}
						</dd>
						<dt class="text-[0.6875rem] font-medium uppercase tracking-wider text-muted-foreground">
							Stay
						</dt>
						<dd class="flex flex-wrap items-baseline gap-x-1.5 text-sm font-medium tabular-nums">
							<span>
								{formatIndiaDate(source.details.check_in)} → {formatIndiaDate(
									source.details.check_out
								)}
							</span>
							<span class="text-xs font-normal text-muted-foreground">
								{sourceNights}
								{sourceNights === 1 ? 'night' : 'nights'}
							</span>
						</dd>
						<dt class="text-[0.6875rem] font-medium uppercase tracking-wider text-muted-foreground">
							Alert before start
						</dt>
						<dd class="text-sm font-medium tabular-nums">{alertLeadLabel}</dd>
						<dt class="text-[0.6875rem] font-medium uppercase tracking-wider text-muted-foreground">
							Ensure opened
						</dt>
						<dd class="text-sm font-medium tabular-nums">{ensureLeadLabel}</dd>
					</dl>
					<p
						class="mt-3 flex items-start gap-1.5 border-t border-border/60 pt-2.5 text-xs leading-relaxed text-muted-foreground"
					>
						<InfoIcon class="mt-0.5 size-3.5 shrink-0" aria-hidden="true" />
						<span>Test starts at least 30 minutes earlier; its stay ends before the real check-in.</span>
					</p>
				</div>

				<FormDateTimePicker
					id="test-scheduled-at"
					name="scheduled_at"
					label="Scheduled"
					bind:date={scheduledDate}
					bind:time={scheduledTime}
					timeLabel="Scheduled time"
					maxValue={scheduledMax}
					disabled={pending}
					required
					invalid={fieldErrors.scheduled_at !== undefined}
					errors={fieldErrors.scheduled_at ? [{ message: fieldErrors.scheduled_at }] : []}
				/>

				<div class="grid gap-4 sm:grid-cols-2">
					<FormDatePicker
						id="test-check-in"
						name="check_in"
						label="Check-in"
						bind:value={checkIn}
						maxValue={stayMax}
						disabled={pending}
						required
						invalid={fieldErrors.check_in !== undefined}
						errors={fieldErrors.check_in ? [{ message: fieldErrors.check_in }] : []}
					/>
					<FormDatePicker
						id="test-check-out"
						name="check_out"
						label="Check-out"
						bind:value={checkOut}
						maxValue={stayMax}
						disabled={pending}
						required
						invalid={fieldErrors.check_out !== undefined}
						errors={fieldErrors.check_out ? [{ message: fieldErrors.check_out }] : []}
					/>
				</div>

				<Field.Field data-invalid={fieldErrors.agent_id ? 'true' : undefined}>
					<Field.Label for="test-agent">Agent</Field.Label>
					<Select.Root
						type="single"
						value={agentId}
						onValueChange={(value) => (agentId = value ?? '')}
						disabled={pending}
					>
						<Select.Trigger id="test-agent" aria-label="Agent" aria-invalid={fieldErrors.agent_id ? 'true' : undefined} aria-describedby={fieldErrors.agent_id ? 'test-agent-error' : undefined}>
							{selectedAgentLabel}
						</Select.Trigger>
						<Select.Content>
							<Select.Item value="" label="Source assignee">Source assignee</Select.Item>
							{#each agents as agent (agent.id)}
								<Select.Item value={agent.id} label={agent.name}>{agent.name}</Select.Item>
							{/each}
						</Select.Content>
					</Select.Root>
					<Field.Error
						id="test-agent-error"
						errors={fieldErrors.agent_id ? [{ message: fieldErrors.agent_id }] : []}
					/>
				</Field.Field>

				<Dialog.Footer>
					<Button type="button" variant="outline" onclick={() => (open = false)} disabled={pending}>
						Cancel
					</Button>
					<Button type="submit" disabled={pending}>
						{pending ? 'Creating…' : 'Create test'}
					</Button>
				</Dialog.Footer>
			</form>
		{/if}
	</Dialog.Content>
</Dialog.Root>
