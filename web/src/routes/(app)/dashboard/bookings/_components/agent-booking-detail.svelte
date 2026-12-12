<script lang="ts">
	import { tick, untrack } from 'svelte';
	import { useQueryClient } from '@tanstack/svelte-query';
	import { api, ApiError } from '#lib/api.js';
	import BookingDocuments from '#lib/components/bookings/booking-documents.svelte';
	import BookingOverview from '#lib/components/bookings/booking-overview.svelte';
	import PassengerIdentity from '#lib/components/bookings/passenger-identity.svelte';
	import BookingKindBadge from '#lib/components/bookings/booking-kind-badge.svelte';
	import { Button } from '#lib/components/ui/button/index.js';
	import * as Card from '#lib/components/ui/card/index.js';
	import * as Field from '#lib/components/ui/field/index.js';
	import { Textarea } from '#lib/components/ui/textarea/index.js';
	import { notifySuccess } from '#lib/notify.js';
	import { session } from '#lib/session.svelte.js';
	import type { BookingDetail, PassengerSummary } from '#lib/types.js';

	const FEEDBACK_LIMIT = 2000;

	let {
		booking,
		queryKey,
		backHref,
		onRevoked
	}: {
		booking: BookingDetail;
		queryKey: readonly unknown[];
		backHref: string;
		onRevoked: () => void;
	} = $props();

	const queryClient = useQueryClient();
	const agentName = $derived(session.account?.user.name ?? null);

	let feedback = $state(untrack(() => booking.agent_feedback ?? ''));
	let touched = $state(false);
	let fieldError = $state<string | null>(null);
	let saving = $state(false);

	// A refetch after saving replaces the booking; pick up the saved text
	// unless the agent already typed something new.
	$effect(() => {
		if (!touched) {
			feedback = booking.agent_feedback ?? '';
		}
	});

	const remaining = $derived(FEEDBACK_LIMIT - feedback.length);

	// The assignment changed under the agent: drop the cached detail so no
	// stale data renders, then show the revocation state.
	async function revoke(): Promise<void> {
		await queryClient.removeQueries({ queryKey });
		onRevoked();
	}

	async function save(event: SubmitEvent): Promise<void> {
		event.preventDefault();
		if (saving) {
			return;
		}
		saving = true;
		fieldError = null;
		try {
			if (feedback.length > FEEDBACK_LIMIT) {
				fieldError = `Feedback must be at most ${FEEDBACK_LIMIT} characters.`;
			} else {
				await api.put(`/api/v1/bookings/${encodeURIComponent(booking.id)}/feedback`, {
					body: { agent_feedback: feedback === '' ? null : feedback }
				});
				touched = false;
				notifySuccess('Feedback saved', 'Your feedback is recorded on this booking.');
				await queryClient.invalidateQueries({ queryKey });
				return;
			}
		} catch (cause) {
			if (cause instanceof ApiError && (cause.status === 403 || cause.status === 404)) {
				await revoke();
				return;
			}
			if (cause instanceof ApiError && cause.status === 422 && cause.fields['agent_feedback']) {
				fieldError = cause.fields['agent_feedback'];
			} else {
				fieldError =
					cause instanceof ApiError ? cause.message : 'Feedback could not be saved.';
			}
		} finally {
			saving = false;
		}
		await tick();
		document.querySelector<HTMLElement>('#feedback-form [name="agent_feedback"]')?.focus();
	}

	async function clear(): Promise<void> {
		if (saving) {
			return;
		}
		saving = true;
		fieldError = null;
		try {
			await api.put(`/api/v1/bookings/${encodeURIComponent(booking.id)}/feedback`, {
				body: { agent_feedback: null }
			});
			touched = false;
			notifySuccess('Feedback cleared', 'Your feedback was removed from this booking.');
			await queryClient.invalidateQueries({ queryKey });
		} catch (cause) {
			if (cause instanceof ApiError && (cause.status === 403 || cause.status === 404)) {
				await revoke();
				return;
			}
			fieldError =
				cause instanceof ApiError ? cause.message : 'Feedback could not be cleared.';
		} finally {
			saving = false;
		}
	}
</script>

{#snippet passengerActions(passenger: PassengerSummary)}
	<PassengerIdentity bookingId={booking.id} passengerId={passenger.id} />
	<BookingDocuments
		bookingId={booking.id}
		{passenger}
		canManage={false}
		onchange={() => queryClient.invalidateQueries({ queryKey })}
	/>
{/snippet}

<div class="mx-auto w-full max-w-5xl space-y-4">
	<div class="flex items-center gap-2">
		<h1 class="min-w-0 break-words text-xl font-semibold">{booking.name}</h1>
		<BookingKindBadge kind={booking.kind} />
	</div>

	<BookingOverview {booking} {agentName} {passengerActions} />

	<Card.Root>
		<Card.Header>
			<Card.Title>Your feedback</Card.Title>
			<Card.Description>Only you and the admins see this text.</Card.Description>
		</Card.Header>
		<Card.Content>
			<form id="feedback-form" class="space-y-3" novalidate onsubmit={save} aria-busy={saving || undefined}>
				<Field.Field data-invalid={fieldError ? 'true' : undefined}>
					<Field.Label for="agent-feedback">Feedback</Field.Label>
					<Textarea
						id="agent-feedback"
						name="agent_feedback"
						maxlength={FEEDBACK_LIMIT}
						rows={4}
						value={feedback}
						oninput={(event) => {
							feedback = event.currentTarget.value;
							touched = true;
						}}
						disabled={saving}
						aria-invalid={fieldError ? 'true' : undefined}
						aria-describedby={fieldError ? 'agent-feedback-error' : 'agent-feedback-count'}
					/>
					<p id="agent-feedback-count" class="text-xs text-muted-foreground">
						{remaining} of {FEEDBACK_LIMIT} characters left
					</p>
					<Field.Error
						id="agent-feedback-error"
						errors={fieldError ? [{ message: fieldError }] : []}
					/>
				</Field.Field>

				<div class="flex flex-wrap gap-2">
					<Button type="submit" disabled={saving}>
						{saving ? 'Saving…' : 'Save feedback'}
					</Button>
					{#if booking.agent_feedback}
						<Button type="button" variant="outline" disabled={saving} onclick={clear}>
							Clear feedback
						</Button>
					{/if}
					<Button type="button" variant="ghost" href={backHref}>Back to bookings</Button>
				</div>
			</form>
		</Card.Content>
	</Card.Root>
</div>
