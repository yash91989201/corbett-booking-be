<script lang="ts" module>
	// One roster row of the admin booking editor. Age stays a string so the
	// number input keeps what the admin typed until submit converts it.
	export interface PassengerRow {
		id?: string;
		name: string;
		gender: string;
		age: string;
		pax_category: string;
		tourist_type: string;
		nationality: string;
		id_type: string;
		id_value: string;
	}

	export function blankPassenger(): PassengerRow {
		return {
			name: '',
			gender: '',
			age: '',
			pax_category: '',
			tourist_type: '',
			nationality: '',
			id_type: '',
			id_value: ''
		};
	}
</script>

<script lang="ts">
	import {
		genderLabels,
		idTypeLabels,
		paxCategoryLabels,
		touristTypeLabels
	} from '#lib/booking.js';
	import { Button } from '#lib/components/ui/button/index.js';
	import * as Field from '#lib/components/ui/field/index.js';
	import { Input } from '#lib/components/ui/input/index.js';
	import * as NativeSelect from '#lib/components/ui/native-select/index.js';

	let {
		index,
		row = $bindable(),
		nationalities,
		errors,
		disabled = false,
		canRemove,
		onRemove
	}: {
		index: number;
		row: PassengerRow;
		nationalities: string[];
		errors: Record<string, string>;
		disabled?: boolean;
		canRemove: boolean;
		onRemove: () => void;
	} = $props();

	const prefix = $derived(`passengers[${index}]`);
	const errorFor = (field: string): string | undefined => errors[`${prefix}.${field}`];
	// Only India accepts Aadhaar or PAN; every other nationality needs a passport.
	const nonIndian = $derived(row.nationality !== '' && row.nationality !== 'India');
	const idOptions = $derived(
		nonIndian ? (['PASSPORT'] as const) : (['AADHAAR', 'PASSPORT', 'PAN_CARD'] as const)
	);
	const idHint = $derived(
		row.id_type === 'AADHAAR'
			? 'Optional 4-digit masked last-four, never the full number.'
			: row.id_type === ''
				? 'Choose an ID type first.'
				: 'Passport or PAN value.'
	);
</script>

<div class="space-y-4 rounded-lg border p-4">
	<div class="flex items-center justify-between gap-3">
		<h3 class="text-sm font-medium">Passenger {index + 1}</h3>
		<Button
			type="button"
			variant="outline"
			size="sm"
			disabled={disabled || !canRemove}
			onclick={onRemove}
		>
			Remove
		</Button>
	</div>

	<div class="grid gap-4 sm:grid-cols-2">
		<Field.Field data-invalid={errorFor('name') ? 'true' : undefined}>
			<Field.Label for="passenger-{index}-name">Name</Field.Label>
			<Input
				id="passenger-{index}-name"
				name="{prefix}.name"
				value={row.name}
				oninput={(event) => (row.name = event.currentTarget.value)}
				autocomplete="off"
				required
				{disabled}
				aria-invalid={errorFor('name') ? 'true' : undefined}
				aria-describedby={errorFor('name') ? `passenger-${index}-name-error` : undefined}
			/>
			<Field.Error
				id="passenger-{index}-name-error"
				errors={errorFor('name') ? [{ message: errorFor('name') }] : []}
			/>
		</Field.Field>

		<Field.Field data-invalid={errorFor('gender') ? 'true' : undefined}>
			<Field.Label for="passenger-{index}-gender">Gender</Field.Label>
			<NativeSelect.Root
				id="passenger-{index}-gender"
				name="{prefix}.gender"
				bind:value={row.gender}
				required
				{disabled}
				aria-invalid={errorFor('gender') ? 'true' : undefined}
				aria-describedby={errorFor('gender') ? `passenger-${index}-gender-error` : undefined}
				class="w-full"
			>
				<NativeSelect.Option value="">Select gender</NativeSelect.Option>
				{#each Object.entries(genderLabels) as [value, label] (value)}
					<NativeSelect.Option {value}>{label}</NativeSelect.Option>
				{/each}
			</NativeSelect.Root>
			<Field.Error
				id="passenger-{index}-gender-error"
				errors={errorFor('gender') ? [{ message: errorFor('gender') }] : []}
			/>
		</Field.Field>

		<Field.Field data-invalid={errorFor('age') ? 'true' : undefined}>
			<Field.Label for="passenger-{index}-age">Age</Field.Label>
			<Input
				id="passenger-{index}-age"
				name="{prefix}.age"
				type="number"
				min="0"
				step="1"
				inputmode="numeric"
				value={row.age}
				oninput={(event) => (row.age = event.currentTarget.value)}
				required
				{disabled}
				aria-invalid={errorFor('age') ? 'true' : undefined}
				aria-describedby={errorFor('age') ? `passenger-${index}-age-error` : undefined}
			/>
			<Field.Error
				id="passenger-{index}-age-error"
				errors={errorFor('age') ? [{ message: errorFor('age') }] : []}
			/>
		</Field.Field>

		<Field.Field data-invalid={errorFor('pax_category') ? 'true' : undefined}>
			<Field.Label for="passenger-{index}-pax-category">Passenger category</Field.Label>
			<NativeSelect.Root
				id="passenger-{index}-pax-category"
				name="{prefix}.pax_category"
				bind:value={row.pax_category}
				required
				{disabled}
				aria-invalid={errorFor('pax_category') ? 'true' : undefined}
				aria-describedby={errorFor('pax_category')
					? `passenger-${index}-pax-category-error`
					: undefined}
				class="w-full"
			>
				<NativeSelect.Option value="">Select category</NativeSelect.Option>
				{#each Object.entries(paxCategoryLabels) as [value, label] (value)}
					<NativeSelect.Option {value}>{label}</NativeSelect.Option>
				{/each}
			</NativeSelect.Root>
			<Field.Error
				id="passenger-{index}-pax-category-error"
				errors={errorFor('pax_category') ? [{ message: errorFor('pax_category') }] : []}
			/>
		</Field.Field>

		<Field.Field data-invalid={errorFor('tourist_type') ? 'true' : undefined}>
			<Field.Label for="passenger-{index}-tourist-type">Tourist type</Field.Label>
			<NativeSelect.Root
				id="passenger-{index}-tourist-type"
				name="{prefix}.tourist_type"
				bind:value={row.tourist_type}
				required
				{disabled}
				aria-invalid={errorFor('tourist_type') ? 'true' : undefined}
				aria-describedby={errorFor('tourist_type')
					? `passenger-${index}-tourist-type-error`
					: undefined}
				class="w-full"
			>
				<NativeSelect.Option value="">Select tourist type</NativeSelect.Option>
				{#each Object.entries(touristTypeLabels) as [value, label] (value)}
					<NativeSelect.Option {value}>{label}</NativeSelect.Option>
				{/each}
			</NativeSelect.Root>
			<Field.Error
				id="passenger-{index}-tourist-type-error"
				errors={errorFor('tourist_type') ? [{ message: errorFor('tourist_type') }] : []}
			/>
		</Field.Field>

		<Field.Field data-invalid={errorFor('nationality') ? 'true' : undefined}>
			<Field.Label for="passenger-{index}-nationality">Nationality</Field.Label>
			<NativeSelect.Root
				id="passenger-{index}-nationality"
				name="{prefix}.nationality"
				value={row.nationality}
				onchange={(event) => {
					row.nationality = event.currentTarget.value;
					if (row.nationality !== '' && row.nationality !== 'India') {
						row.id_type = 'PASSPORT';
					}
				}}
				required
				{disabled}
				aria-invalid={errorFor('nationality') ? 'true' : undefined}
				aria-describedby={errorFor('nationality')
					? `passenger-${index}-nationality-error`
					: undefined}
				class="w-full"
			>
				<NativeSelect.Option value="">Select nationality</NativeSelect.Option>
				{#if row.nationality !== '' && !nationalities.includes(row.nationality)}
					<NativeSelect.Option value={row.nationality}>{row.nationality}</NativeSelect.Option>
				{/if}
				{#each nationalities as nationality (nationality)}
					<NativeSelect.Option value={nationality}>{nationality}</NativeSelect.Option>
				{/each}
			</NativeSelect.Root>
			<Field.Error
				id="passenger-{index}-nationality-error"
				errors={errorFor('nationality') ? [{ message: errorFor('nationality') }] : []}
			/>
		</Field.Field>

		<Field.Field data-invalid={errorFor('id_type') ? 'true' : undefined}>
			<Field.Label for="passenger-{index}-id-type">ID type</Field.Label>
			<NativeSelect.Root
				id="passenger-{index}-id-type"
				name="{prefix}.id_type"
				bind:value={row.id_type}
				required
				disabled={disabled || nonIndian}
				aria-invalid={errorFor('id_type') ? 'true' : undefined}
				aria-describedby={errorFor('id_type') ? `passenger-${index}-id-type-error` : undefined}
				class="w-full"
			>
				<NativeSelect.Option value="">Select ID type</NativeSelect.Option>
				{#each idOptions as value (value)}
					<NativeSelect.Option {value}>{idTypeLabels[value]}</NativeSelect.Option>
				{/each}
			</NativeSelect.Root>
			<Field.Error
				id="passenger-{index}-id-type-error"
				errors={errorFor('id_type') ? [{ message: errorFor('id_type') }] : []}
			/>
		</Field.Field>

		<Field.Field data-invalid={errorFor('id_value') ? 'true' : undefined}>
			<Field.Label for="passenger-{index}-id-value">ID value</Field.Label>
			<Field.Description>{idHint}</Field.Description>
			<Input
				id="passenger-{index}-id-value"
				name="{prefix}.id_value"
				value={row.id_value}
				oninput={(event) => (row.id_value = event.currentTarget.value)}
				autocomplete="off"
				{disabled}
				aria-invalid={errorFor('id_value') ? 'true' : undefined}
				aria-describedby={errorFor('id_value')
					? `passenger-${index}-id-value-error`
					: undefined}
			/>
			<Field.Error
				id="passenger-{index}-id-value-error"
				errors={errorFor('id_value') ? [{ message: errorFor('id_value') }] : []}
			/>
		</Field.Field>
	</div>
</div>
