<script lang="ts">
	import { tick, untrack } from 'svelte';
	import { ApiError } from '#lib/api.js';
	import { paxCategoryLabels, paymentTypeLabels } from '#lib/booking.js';
	import { indiaDateTimeInput, toIndiaTimestamp } from '#lib/format.js';
	import * as Alert from '#lib/components/ui/alert/index.js';
	import { Button } from '#lib/components/ui/button/index.js';
	import * as Card from '#lib/components/ui/card/index.js';
	import * as Field from '#lib/components/ui/field/index.js';
	import { Input } from '#lib/components/ui/input/index.js';
	import * as NativeSelect from '#lib/components/ui/native-select/index.js';
	import type {
		BookingDetail,
		BookingWrite,
		PassengerInput,
		StaffAccount
	} from '#lib/types.js';
	import PassengerEditor, { blankPassenger, type PassengerRow } from './passenger-editor.svelte';

	const fieldOrder = [
		'name',
		'agent_id',
		'scheduled_at',
		'check_in',
		'check_out',
		'room_count',
		'stay_name',
		'room_name',
		'settings.whatsapp_number',
		'settings.payment_type',
		'settings.phase_2_accelerator',
		'settings.qr_zoom',
		'settings.booking_alert_minutes',
		'settings.auto_trigger_start_at',
		'settings.auto_trigger_end_at'
	] as const;
	const rosterFields = [
		'name',
		'gender',
		'age',
		'pax_category',
		'tourist_type',
		'nationality',
		'id_type',
		'id_value'
	] as const;
	const paxKeys = ['indian', 'foreigner', 'senior_citizen', 'student', 'children'] as const;

	function toRow(passenger: BookingDetail['passengers'][number]): PassengerRow {
		return {
			id: passenger.id,
			name: passenger.name,
			gender: passenger.gender,
			age: String(passenger.age),
			pax_category: passenger.pax_category,
			tourist_type: passenger.tourist_type,
			nationality: passenger.nationality,
			id_type: passenger.id_type,
			// Identity values are write-only; a blank keeps the stored value.
			id_value: ''
		};
	}

	let {
		mode,
		initial = null,
		agents,
		nationalities,
		detailHref,
		cancelHref,
		onSave,
		onReload
	}: {
		mode: 'create' | 'edit';
		initial?: BookingDetail | null;
		agents: StaffAccount[];
		nationalities: string[];
		detailHref: string | null;
		cancelHref: string;
		onSave: (body: BookingWrite) => Promise<void>;
		onReload?: () => Promise<BookingDetail | null>;
	} = $props();

	// The page remounts this editor under a key after a reload, so the
	// initial booking is read once rather than tracked.
	const start = untrack(() => ({
		name: initial?.name ?? '',
		agentId: initial?.agent_id ?? '',
		scheduledAt: initial ? indiaDateTimeInput(initial.scheduled_at) : '',
		checkIn: initial?.details.check_in ?? '',
		checkOut: initial?.details.check_out ?? '',
		roomCount: String(initial?.details.room_count ?? 1),
		stayName: initial?.details.stay_name ?? '',
		roomName: initial?.details.room_name ?? '',
		whatsapp: initial?.settings.whatsapp_number ?? '',
		paymentType: initial?.settings.payment_type ?? '',
		accelerator:
			initial?.settings.phase_2_accelerator !== undefined
				? String(initial.settings.phase_2_accelerator)
				: '',
		qrZoom: initial?.settings.qr_zoom !== undefined ? String(initial.settings.qr_zoom) : '',
		alertMinutes:
			initial?.settings.booking_alert_minutes !== undefined
				? String(initial.settings.booking_alert_minutes)
				: '',
		triggerStart: initial?.settings.auto_trigger_start_at
			? indiaDateTimeInput(initial.settings.auto_trigger_start_at)
			: '',
		triggerEnd: initial?.settings.auto_trigger_end_at
			? indiaDateTimeInput(initial.settings.auto_trigger_end_at)
			: '',
		passengers: (initial ? initial.passengers.map(toRow) : [blankPassenger()]) as PassengerRow[]
	}));

	let name = $state(start.name);
	let agentId = $state(start.agentId);
	let scheduledAt = $state(start.scheduledAt);
	let checkIn = $state(start.checkIn);
	let checkOut = $state(start.checkOut);
	let roomCount = $state(start.roomCount);
	let stayName = $state(start.stayName);
	let roomName = $state(start.roomName);
	let whatsapp = $state(start.whatsapp);
	let paymentType = $state(start.paymentType);
	let accelerator = $state(start.accelerator);
	let qrZoom = $state(start.qrZoom);
	let alertMinutes = $state(start.alertMinutes);
	let triggerStart = $state(start.triggerStart);
	let triggerEnd = $state(start.triggerEnd);
	let passengers = $state<PassengerRow[]>(start.passengers);
	let fieldErrors = $state<Record<string, string>>({});
	let formError = $state<string | null>(null);
	let conflict = $state<{ kind: 'stale' | 'started'; message: string } | null>(null);
	let submitting = $state(false);

	// The five counters mirror the roster; they are displayed read-only and
	// the derived values are sent as pax_count.
	const paxCounts = $derived.by(() => {
		const counts: Record<(typeof paxKeys)[number], number> = {
			indian: 0,
			foreigner: 0,
			senior_citizen: 0,
			student: 0,
			children: 0
		};
		for (const passenger of passengers) {
			if (passenger.pax_category in counts) {
				counts[passenger.pax_category as (typeof paxKeys)[number]] += 1;
			}
		}
		return counts;
	});

	const errorFor = (field: string): string | undefined => fieldErrors[field];
	const rosterError = $derived(errorFor('passengers'));
	const paxError = $derived(paxKeys.map((key) => errorFor(`pax_count.${key}`)).find(Boolean));

	function resetFrom(detail: BookingDetail): void {
		name = detail.name;
		agentId = detail.agent_id ?? '';
		scheduledAt = indiaDateTimeInput(detail.scheduled_at);
		checkIn = detail.details.check_in;
		checkOut = detail.details.check_out;
		roomCount = String(detail.details.room_count);
		stayName = detail.details.stay_name;
		roomName = detail.details.room_name;
		whatsapp = detail.settings.whatsapp_number ?? '';
		paymentType = detail.settings.payment_type ?? '';
		accelerator =
			detail.settings.phase_2_accelerator !== undefined
				? String(detail.settings.phase_2_accelerator)
				: '';
		qrZoom = detail.settings.qr_zoom !== undefined ? String(detail.settings.qr_zoom) : '';
		alertMinutes =
			detail.settings.booking_alert_minutes !== undefined
				? String(detail.settings.booking_alert_minutes)
				: '';
		triggerStart = detail.settings.auto_trigger_start_at
			? indiaDateTimeInput(detail.settings.auto_trigger_start_at)
			: '';
		triggerEnd = detail.settings.auto_trigger_end_at
			? indiaDateTimeInput(detail.settings.auto_trigger_end_at)
			: '';
		passengers = detail.passengers.map(toRow);
		fieldErrors = {};
		formError = null;
		conflict = null;
	}

	function buildPayload(): BookingWrite {
		const roster: PassengerInput[] = passengers.map((row, position) => {
			const input: PassengerInput = {
				position: position + 1,
				name: row.name,
				gender: row.gender as PassengerInput['gender'],
				age: row.age === '' ? NaN : Number(row.age),
				pax_category: row.pax_category as PassengerInput['pax_category'],
				tourist_type: row.tourist_type as PassengerInput['tourist_type'],
				nationality: row.nationality,
				id_type: row.id_type as PassengerInput['id_type']
			};
			if (row.id) {
				input.id = row.id;
			}
			if (row.id_value.trim() !== '') {
				input.id_value = row.id_value;
			}
			return input;
		});
		return {
			name,
			agent_id: agentId,
			scheduled_at: toIndiaTimestamp(scheduledAt),
			settings: {
				...(whatsapp.trim() !== '' ? { whatsapp_number: whatsapp } : {}),
				...(paymentType !== '' ? { payment_type: paymentType as BookingWrite['settings']['payment_type'] } : {}),
				...(accelerator !== '' ? { phase_2_accelerator: Number(accelerator) } : {}),
				...(qrZoom !== '' ? { qr_zoom: Number(qrZoom) } : {}),
				...(alertMinutes !== '' ? { booking_alert_minutes: Number(alertMinutes) } : {}),
				...(triggerStart !== '' ? { auto_trigger_start_at: toIndiaTimestamp(triggerStart) } : {}),
				...(triggerEnd !== '' ? { auto_trigger_end_at: toIndiaTimestamp(triggerEnd) } : {})
		},
		details: {
			check_in: checkIn,
			check_out: checkOut,
			room_count: Number(roomCount),
			stay_name: stayName,
			room_name: roomName
		},
		pax_count: { ...paxCounts },
		passengers: roster
		};
	}

	async function focusFirstInvalid(): Promise<void> {
		await tick();
		const keys = new Set(Object.keys(fieldErrors));
		const ordered: string[] = [];
		for (const key of fieldOrder) {
			if (keys.has(key)) {
				ordered.push(key);
			}
		}
		for (let index = 0; index < passengers.length; index += 1) {
			for (const field of rosterFields) {
				const key = `passengers[${index}].${field}`;
				if (keys.has(key)) {
					ordered.push(key);
				}
			}
		}
		for (const key of keys) {
			if (!ordered.includes(key)) {
				ordered.push(key);
			}
		}
		for (const key of ordered) {
			const element = document.querySelector<HTMLElement>(
				`#booking-form [name="${CSS.escape(key)}"]`
			);
			if (element) {
				element.focus();
				return;
			}
		}
	}

	async function submit(event: SubmitEvent): Promise<void> {
		event.preventDefault();
		if (submitting) {
			return;
		}
		submitting = true;
		fieldErrors = {};
		formError = null;
		conflict = null;
		// A blank age is omitted from the JSON body, which the API reports as a
		// form-level roster error instead of a field error.
		const missingAge = passengers.findIndex((row) => row.age.trim() === '');
		if (missingAge >= 0) {
			fieldErrors = { [`passengers[${missingAge}].age`]: 'Age is required.' };
			submitting = false;
			await focusFirstInvalid();
			return;
		}
		try {
			await onSave(buildPayload());
		} catch (cause) {
			// Fields must be enabled again before focus can move to one.
			submitting = false;
			// Every rejection keeps the entered values; only the messages change.
			if (cause instanceof ApiError && cause.status === 422) {
				fieldErrors = { ...cause.fields };
				await focusFirstInvalid();
			} else if (cause instanceof ApiError && cause.status === 409) {
				conflict =
					cause.code === 'stale_revision'
						? { kind: 'stale', message: cause.message }
						: { kind: 'started', message: cause.message };
			} else if (cause instanceof ApiError) {
				formError = cause.message;
			} else {
				formError = 'Something went wrong. Please try again.';
			}
		} finally {
			submitting = false;
		}
	}

	async function reload(): Promise<void> {
		if (!onReload) {
			return;
		}
		const fresh = await onReload();
		if (fresh) {
			resetFrom(fresh);
		}
	}
</script>

<form id="booking-form" class="space-y-6" novalidate onsubmit={submit} aria-busy={submitting || undefined}>
	{#if conflict}
		<Alert.Root variant="destructive">
			<Alert.Title>
				{conflict.kind === 'stale' ? 'The booking changed' : 'The booking already started'}
			</Alert.Title>
			<Alert.Description>
				{conflict.message}
				{#if conflict.kind === 'stale'}
					Your entered values are kept. Reload to edit the latest version.
				{:else}
					Only CREATED bookings can be edited.
				{/if}
			</Alert.Description>
			<div class="mt-3 flex flex-wrap gap-2">
				{#if conflict.kind === 'stale' && onReload}
					<Button type="button" variant="outline" size="sm" onclick={reload}>
						Reload booking
					</Button>
				{/if}
				{#if detailHref}
					<Button type="button" variant="outline" size="sm" href={detailHref}>
						Back to detail
					</Button>
				{/if}
			</div>
		</Alert.Root>
	{/if}

	{#if formError}
		<Alert.Root variant="destructive">
			<Alert.Title>{mode === 'create' ? 'Booking could not be created' : 'Booking could not be saved'}</Alert.Title>
			<Alert.Description>{formError}</Alert.Description>
		</Alert.Root>
	{/if}

	<Card.Root>
		<Card.Header>
			<Card.Title>Booking</Card.Title>
			<Card.Description>Assignment and schedule. Times are entered in Asia/Kolkata.</Card.Description>
		</Card.Header>
		<Card.Content class="grid gap-4 sm:grid-cols-2">
			<Field.Field data-invalid={errorFor('name') ? 'true' : undefined}>
				<Field.Label for="booking-name">Name</Field.Label>
				<Input
					id="booking-name"
					name="name"
					value={name}
					oninput={(event) => (name = event.currentTarget.value)}
					autocomplete="off"
					required
					disabled={submitting}
					aria-invalid={errorFor('name') ? 'true' : undefined}
					aria-describedby={errorFor('name') ? 'booking-name-error' : undefined}
				/>
				<Field.Error
					id="booking-name-error"
					errors={errorFor('name') ? [{ message: errorFor('name') }] : []}
				/>
			</Field.Field>

			<Field.Field data-invalid={errorFor('agent_id') ? 'true' : undefined}>
				<Field.Label for="booking-agent">Agent</Field.Label>
				<NativeSelect.Root
					id="booking-agent"
					name="agent_id"
					bind:value={agentId}
					required
					disabled={submitting}
					aria-invalid={errorFor('agent_id') ? 'true' : undefined}
					aria-describedby={errorFor('agent_id') ? 'booking-agent-error' : undefined}
					class="w-full"
				>
					<NativeSelect.Option value="">Select agent</NativeSelect.Option>
					{#each agents as agent (agent.id)}
						<NativeSelect.Option value={agent.id}>{agent.name}</NativeSelect.Option>
					{/each}
				</NativeSelect.Root>
				<Field.Error
					id="booking-agent-error"
					errors={errorFor('agent_id') ? [{ message: errorFor('agent_id') }] : []}
				/>
			</Field.Field>

			<Field.Field data-invalid={errorFor('scheduled_at') ? 'true' : undefined}>
				<Field.Label for="booking-scheduled-at">Scheduled at</Field.Label>
				<Field.Description>Asia/Kolkata</Field.Description>
				<Input
					id="booking-scheduled-at"
					name="scheduled_at"
					type="datetime-local"
					value={scheduledAt}
					oninput={(event) => (scheduledAt = event.currentTarget.value)}
					required
					disabled={submitting}
					aria-invalid={errorFor('scheduled_at') ? 'true' : undefined}
					aria-describedby={errorFor('scheduled_at') ? 'booking-scheduled-at-error' : undefined}
				/>
				<Field.Error
					id="booking-scheduled-at-error"
					errors={errorFor('scheduled_at') ? [{ message: errorFor('scheduled_at') }] : []}
				/>
			</Field.Field>
		</Card.Content>
	</Card.Root>

	<Card.Root>
		<Card.Header>
			<Card.Title>Stay</Card.Title>
			<Card.Description>Check-in and check-out are calendar dates.</Card.Description>
		</Card.Header>
		<Card.Content class="grid gap-4 sm:grid-cols-2">
			<Field.Field data-invalid={errorFor('check_in') ? 'true' : undefined}>
				<Field.Label for="booking-check-in">Check-in</Field.Label>
				<Input
					id="booking-check-in"
					name="check_in"
					type="date"
					value={checkIn}
					oninput={(event) => (checkIn = event.currentTarget.value)}
					required
					disabled={submitting}
					aria-invalid={errorFor('check_in') ? 'true' : undefined}
					aria-describedby={errorFor('check_in') ? 'booking-check-in-error' : undefined}
				/>
				<Field.Error
					id="booking-check-in-error"
					errors={errorFor('check_in') ? [{ message: errorFor('check_in') }] : []}
				/>
			</Field.Field>

			<Field.Field data-invalid={errorFor('check_out') ? 'true' : undefined}>
				<Field.Label for="booking-check-out">Check-out</Field.Label>
				<Input
					id="booking-check-out"
					name="check_out"
					type="date"
					value={checkOut}
					oninput={(event) => (checkOut = event.currentTarget.value)}
					required
					disabled={submitting}
					aria-invalid={errorFor('check_out') ? 'true' : undefined}
					aria-describedby={errorFor('check_out') ? 'booking-check-out-error' : undefined}
				/>
				<Field.Error
					id="booking-check-out-error"
					errors={errorFor('check_out') ? [{ message: errorFor('check_out') }] : []}
				/>
			</Field.Field>

			<Field.Field data-invalid={errorFor('room_count') ? 'true' : undefined}>
				<Field.Label for="booking-room-count">Rooms</Field.Label>
				<NativeSelect.Root
					id="booking-room-count"
					name="room_count"
					bind:value={roomCount}
					required
					disabled={submitting}
					aria-invalid={errorFor('room_count') ? 'true' : undefined}
					aria-describedby={errorFor('room_count') ? 'booking-room-count-error' : undefined}
					class="w-full"
				>
					{#each ['1', '2', '3'] as count (count)}
						<NativeSelect.Option value={count}>{count}</NativeSelect.Option>
					{/each}
				</NativeSelect.Root>
				<Field.Error
					id="booking-room-count-error"
					errors={errorFor('room_count') ? [{ message: errorFor('room_count') }] : []}
				/>
			</Field.Field>

			<Field.Field data-invalid={errorFor('stay_name') ? 'true' : undefined}>
				<Field.Label for="booking-stay-name">Stay name</Field.Label>
				<Input
					id="booking-stay-name"
					name="stay_name"
					value={stayName}
					oninput={(event) => (stayName = event.currentTarget.value)}
					autocomplete="off"
					required
					disabled={submitting}
					aria-invalid={errorFor('stay_name') ? 'true' : undefined}
					aria-describedby={errorFor('stay_name') ? 'booking-stay-name-error' : undefined}
				/>
				<Field.Error
					id="booking-stay-name-error"
					errors={errorFor('stay_name') ? [{ message: errorFor('stay_name') }] : []}
				/>
			</Field.Field>

			<Field.Field data-invalid={errorFor('room_name') ? 'true' : undefined}>
				<Field.Label for="booking-room-name">Room name</Field.Label>
				<Input
					id="booking-room-name"
					name="room_name"
					value={roomName}
					oninput={(event) => (roomName = event.currentTarget.value)}
					autocomplete="off"
					required
					disabled={submitting}
					aria-invalid={errorFor('room_name') ? 'true' : undefined}
					aria-describedby={errorFor('room_name') ? 'booking-room-name-error' : undefined}
				/>
				<Field.Error
					id="booking-room-name-error"
					errors={errorFor('room_name') ? [{ message: errorFor('room_name') }] : []}
				/>
			</Field.Field>
		</Card.Content>
	</Card.Root>

	<Card.Root>
		<Card.Header>
			<Card.Title>Passengers</Card.Title>
			<Card.Description>
				1 to 6 rows. The counters below follow the roster and are sent with the booking.
			</Card.Description>
		</Card.Header>
		<Card.Content class="space-y-4">
			{#if rosterError}
				<Field.Error errors={[{ message: rosterError }]} />
			{/if}

			{#each passengers as _, index (index)}
				<PassengerEditor
					{index}
					bind:row={passengers[index]}
					{nationalities}
					errors={fieldErrors}
					disabled={submitting}
					canRemove={passengers.length > 1}
					onRemove={() => {
						passengers = passengers.filter((_, position) => position !== index);
					}}
				/>
			{/each}

			<Button
				type="button"
				variant="outline"
				disabled={submitting || passengers.length >= 6}
				onclick={() => {
					passengers = [...passengers, blankPassenger()];
				}}
			>
				Add passenger
			</Button>

			<div class="rounded-lg border p-4">
				<p class="text-sm font-medium">Passenger counters</p>
				<dl class="mt-2 grid grid-cols-2 gap-2 text-sm sm:grid-cols-5">
					{#each paxKeys as key (key)}
						<div>
							<dt class="text-muted-foreground">{paxCategoryLabels[key]}</dt>
							<dd>{paxCounts[key]}</dd>
						</div>
					{/each}
				</dl>
				{#if paxError}
					<Field.Error errors={[{ message: paxError }]} />
				{/if}
			</div>
		</Card.Content>
	</Card.Root>

	<Card.Root>
		<Card.Header>
			<Card.Title>Settings</Card.Title>
			<Card.Description>All optional. Trigger times are entered in Asia/Kolkata.</Card.Description>
		</Card.Header>
		<Card.Content class="grid gap-4 sm:grid-cols-2">
			<Field.Field data-invalid={errorFor('settings.whatsapp_number') ? 'true' : undefined}>
				<Field.Label for="booking-whatsapp">WhatsApp number</Field.Label>
				<Input
					id="booking-whatsapp"
					name="settings.whatsapp_number"
					type="tel"
					placeholder="+919876543210"
					value={whatsapp}
					oninput={(event) => (whatsapp = event.currentTarget.value)}
					disabled={submitting}
					aria-invalid={errorFor('settings.whatsapp_number') ? 'true' : undefined}
					aria-describedby={errorFor('settings.whatsapp_number')
						? 'booking-whatsapp-error'
						: undefined}
				/>
				<Field.Error
					id="booking-whatsapp-error"
					errors={errorFor('settings.whatsapp_number')
						? [{ message: errorFor('settings.whatsapp_number') }]
						: []}
				/>
			</Field.Field>

			<Field.Field data-invalid={errorFor('settings.payment_type') ? 'true' : undefined}>
				<Field.Label for="booking-payment-type">Payment type</Field.Label>
				<NativeSelect.Root
					id="booking-payment-type"
					name="settings.payment_type"
					bind:value={paymentType}
					disabled={submitting}
					aria-invalid={errorFor('settings.payment_type') ? 'true' : undefined}
					aria-describedby={errorFor('settings.payment_type')
						? 'booking-payment-type-error'
						: undefined}
					class="w-full"
				>
					<NativeSelect.Option value="">Not set</NativeSelect.Option>
					{#each Object.entries(paymentTypeLabels) as [value, label] (value)}
						<NativeSelect.Option {value}>{label}</NativeSelect.Option>
					{/each}
				</NativeSelect.Root>
				<Field.Error
					id="booking-payment-type-error"
					errors={errorFor('settings.payment_type')
						? [{ message: errorFor('settings.payment_type') }]
						: []}
				/>
			</Field.Field>

			<Field.Field data-invalid={errorFor('settings.phase_2_accelerator') ? 'true' : undefined}>
				<Field.Label for="booking-accelerator">Phase 2 accelerator</Field.Label>
				<Input
					id="booking-accelerator"
					name="settings.phase_2_accelerator"
					type="number"
					min="1.1"
					max="2"
					step="0.1"
					placeholder="1.1 – 2.0"
					value={accelerator}
					oninput={(event) => (accelerator = event.currentTarget.value)}
					disabled={submitting}
					aria-invalid={errorFor('settings.phase_2_accelerator') ? 'true' : undefined}
					aria-describedby={errorFor('settings.phase_2_accelerator')
						? 'booking-accelerator-error'
						: undefined}
				/>
				<Field.Error
					id="booking-accelerator-error"
					errors={errorFor('settings.phase_2_accelerator')
						? [{ message: errorFor('settings.phase_2_accelerator') }]
						: []}
				/>
			</Field.Field>

			<Field.Field data-invalid={errorFor('settings.qr_zoom') ? 'true' : undefined}>
				<Field.Label for="booking-qr-zoom">QR zoom</Field.Label>
				<Input
					id="booking-qr-zoom"
					name="settings.qr_zoom"
					type="number"
					min="1.1"
					max="2"
					step="0.1"
					placeholder="1.1 – 2.0"
					value={qrZoom}
					oninput={(event) => (qrZoom = event.currentTarget.value)}
					disabled={submitting}
					aria-invalid={errorFor('settings.qr_zoom') ? 'true' : undefined}
					aria-describedby={errorFor('settings.qr_zoom') ? 'booking-qr-zoom-error' : undefined}
				/>
				<Field.Error
					id="booking-qr-zoom-error"
					errors={errorFor('settings.qr_zoom') ? [{ message: errorFor('settings.qr_zoom') }] : []}
				/>
			</Field.Field>

			<Field.Field data-invalid={errorFor('settings.booking_alert_minutes') ? 'true' : undefined}>
				<Field.Label for="booking-alert-minutes">Alert minutes</Field.Label>
				<Input
					id="booking-alert-minutes"
					name="settings.booking_alert_minutes"
					type="number"
					min="0"
					step="1"
					placeholder="Minutes before start"
					value={alertMinutes}
					oninput={(event) => (alertMinutes = event.currentTarget.value)}
					disabled={submitting}
					aria-invalid={errorFor('settings.booking_alert_minutes') ? 'true' : undefined}
					aria-describedby={errorFor('settings.booking_alert_minutes')
						? 'booking-alert-minutes-error'
						: undefined}
				/>
				<Field.Error
					id="booking-alert-minutes-error"
					errors={errorFor('settings.booking_alert_minutes')
						? [{ message: errorFor('settings.booking_alert_minutes') }]
						: []}
				/>
			</Field.Field>

			<Field.Field data-invalid={errorFor('settings.auto_trigger_start_at') ? 'true' : undefined}>
				<Field.Label for="booking-trigger-start">Auto trigger start</Field.Label>
				<Field.Description>Asia/Kolkata</Field.Description>
				<Input
					id="booking-trigger-start"
					name="settings.auto_trigger_start_at"
					type="datetime-local"
					value={triggerStart}
					oninput={(event) => (triggerStart = event.currentTarget.value)}
					disabled={submitting}
					aria-invalid={errorFor('settings.auto_trigger_start_at') ? 'true' : undefined}
					aria-describedby={errorFor('settings.auto_trigger_start_at')
						? 'booking-trigger-start-error'
						: undefined}
				/>
				<Field.Error
					id="booking-trigger-start-error"
					errors={errorFor('settings.auto_trigger_start_at')
						? [{ message: errorFor('settings.auto_trigger_start_at') }]
						: []}
				/>
			</Field.Field>

			<Field.Field data-invalid={errorFor('settings.auto_trigger_end_at') ? 'true' : undefined}>
				<Field.Label for="booking-trigger-end">Auto trigger end</Field.Label>
				<Field.Description>Asia/Kolkata</Field.Description>
				<Input
					id="booking-trigger-end"
					name="settings.auto_trigger_end_at"
					type="datetime-local"
					value={triggerEnd}
					oninput={(event) => (triggerEnd = event.currentTarget.value)}
					disabled={submitting}
					aria-invalid={errorFor('settings.auto_trigger_end_at') ? 'true' : undefined}
					aria-describedby={errorFor('settings.auto_trigger_end_at')
						? 'booking-trigger-end-error'
						: undefined}
				/>
				<Field.Error
					id="booking-trigger-end-error"
					errors={errorFor('settings.auto_trigger_end_at')
						? [{ message: errorFor('settings.auto_trigger_end_at') }]
						: []}
				/>
			</Field.Field>
		</Card.Content>
	</Card.Root>

	<div class="flex flex-wrap gap-2">
		<Button type="submit" disabled={submitting}>
			{submitting ? 'Saving…' : mode === 'create' ? 'Create booking' : 'Save changes'}
		</Button>
		<Button type="button" variant="outline" href={cancelHref}>Cancel</Button>
	</div>
</form>
