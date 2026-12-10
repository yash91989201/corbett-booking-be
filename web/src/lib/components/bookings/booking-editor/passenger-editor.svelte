<script lang="ts" module>
	export type PassengerDocumentSide = 'front' | 'back';

	// One image chosen for create; the wizard resolves the roster position on
	// submit. Files never enter a persisted draft.
	export interface PassengerDocumentUpload {
		position: number;
		side: PassengerDocumentSide;
		file: File;
	}

	// One roster row of the admin booking editor. Age stays a string so the
	// number input keeps what the admin typed until submit converts it.
	export interface PassengerRow {
		id?: string;
		name: string;
		gender: string;
		birth_year: string;
		pax_category: string;
		tourist_type: string;
		nationality: string;
		id_type: string;
		id_value: string;
		front: File | null;
		back: File | null;
	}

	export function blankPassenger(): PassengerRow {
		return {
			name: '',
			gender: '',
			birth_year: '',
			pax_category: '',
			tourist_type: '',
			nationality: '',
			id_type: '',
			id_value: '',
			front: null,
			back: null
		};
	}
</script>

<script lang="ts">
	import {
		genderLabels,
		idTypeLabels,
		idValueSpec,
		normalizeIdValue,
		paxCategoryLabels,
		touristTypeLabels
	} from '#lib/booking.js';
	import { documentFileError, idValueFieldError } from '#lib/schema/passenger.js';
	import { formatFileSize } from '#lib/format.js';
	import EyeIcon from '@lucide/svelte/icons/eye';
	import ImagePlusIcon from '@lucide/svelte/icons/image-plus';
	import InfoIcon from '@lucide/svelte/icons/info';
	import RefreshCwIcon from '@lucide/svelte/icons/refresh-cw';
	import Trash2Icon from '@lucide/svelte/icons/trash-2';
	import * as Attachment from '#lib/components/ui/attachment/index.js';
	import { Button } from '#lib/components/ui/button/index.js';
	import * as Dialog from '#lib/components/ui/dialog/index.js';
	import * as Field from '#lib/components/ui/field/index.js';
	import { FormCombobox } from '#lib/components/ui/form/index.js';
	import { Input } from '#lib/components/ui/input/index.js';
	import * as InputGroup from '#lib/components/ui/input-group/index.js';
	import * as Select from '#lib/components/ui/select/index.js';
	import * as Tooltip from '#lib/components/ui/tooltip/index.js';

	let {
		index,
		row = $bindable(),
		nationalities,
		errors,
		disabled = false,
		childrenFull = false,
		requireIdValue = false,
		requireDocuments = false,
		onclearerror,
		onfileerror
	}: {
		index: number;
		row: PassengerRow;
		nationalities: string[];
		errors: Record<string, string>;
		disabled?: boolean;
		childrenFull?: boolean;
		requireIdValue?: boolean;
		requireDocuments?: boolean;
		onclearerror?: (field: string) => void;
		onfileerror?: (field: string, message: string) => void;
	} = $props();

	const prefix = $derived(`passengers[${index}]`);
	const errorFor = (field: string): string | undefined => errors[`${prefix}.${field}`];
	// Only India accepts Aadhaar or PAN; every other nationality needs a passport.
	const nonIndian = $derived(row.nationality !== '' && row.nationality !== 'India');
	const idOptions = $derived(
		nonIndian ? (['PASSPORT'] as const) : (['AADHAAR', 'PASSPORT', 'PAN_CARD'] as const)
	);
	const panelLabel = $derived(
		row.name.trim() === '' ? `PAX ${index + 1}` : `PAX ${index + 1} - ${row.name.trim()}`
	);
	const genderLabel = $derived(
		row.gender === ''
			? 'Select gender'
			: (genderLabels[row.gender as keyof typeof genderLabels] ?? row.gender)
	);
	const paxCategoryLabel = $derived(
		row.pax_category === ''
			? 'Select category'
			: (paxCategoryLabels[row.pax_category as keyof typeof paxCategoryLabels] ??
					row.pax_category)
	);
	const touristTypeLabel = $derived(
		row.tourist_type === ''
			? 'Select tourist type'
			: (touristTypeLabels[row.tourist_type as keyof typeof touristTypeLabels] ??
					row.tourist_type)
	);
	const idTypeLabel = $derived(
		row.id_type === ''
			? 'Select ID type'
			: (idTypeLabels[row.id_type as keyof typeof idTypeLabels] ?? row.id_type)
	);
	const idSpec = $derived(idValueSpec(row.id_type, row.nationality));
	const localIdValueError = $derived(
		idSpec ? (idValueFieldError(row.id_type, row.nationality, row.id_value) ?? null) : null
	);
	const idValueErrorMessage = $derived(errorFor('id_value') ?? localIdValueError);
	const nationalityOptions = $derived(
		nationalities.map((value) => ({ value, label: value }))
	);
	const age = $derived.by(() => {
		const year = Number(row.birth_year);
		return row.birth_year.trim() !== '' && Number.isFinite(year)
			? new Date().getFullYear() - year
			: null;
	});
	const isSenior = $derived(age !== null && age >= 60);
	const seniorUnavailable = $derived(age !== null && age < 60);

	// Age 60+ is fixed to senior citizen; below 60 releases the field.
	// The released row defaults to Indian so its type count stays accounted for.
	$effect(() => {
		if (isSenior) {
			row.pax_category = 'senior_citizen';
			onclearerror?.(`${prefix}.pax_category`);
		} else if (seniorUnavailable && row.pax_category === 'senior_citizen') {
			row.pax_category = 'indian';
		}
	});

	// An Indian tourist type fills a blank nationality, including restored drafts.
	$effect(() => {
		if (row.tourist_type === 'INDIA_SAARC_OCI' && row.nationality === '') {
			row.nationality = 'India';
			onclearerror?.(`${prefix}.nationality`);
		}
	});

	// Every allowed identity type accepts images.
	let documentErrors = $state<Record<PassengerDocumentSide, string | undefined>>({
		front: undefined,
		back: undefined
	});
	let frontInput = $state<HTMLInputElement | null>(null);
	let backInput = $state<HTMLInputElement | null>(null);
	let frontPreview = $state<string | null>(null);
	let backPreview = $state<string | null>(null);

	function chooseDocument(
		event: Event & { currentTarget: HTMLInputElement },
		side: PassengerDocumentSide
	): void {
		const input = event.currentTarget;
		const file = input.files?.[0] ?? null;
		input.value = '';
		if (!file) return;
		const message = documentFileError(file);
		if (message) {
			documentErrors = { ...documentErrors, [side]: message };
			onfileerror?.(`${prefix}.documents.${side}`, message);
			return;
		}
		documentErrors = { ...documentErrors, [side]: undefined };
		row[side] = file;
		onclearerror?.(`${prefix}.documents.${side}`);
	}

	function removeDocument(side: PassengerDocumentSide): void {
		row[side] = null;
		documentErrors = { ...documentErrors, [side]: undefined };
		onclearerror?.(`${prefix}.documents.${side}`);
	}

	let previewOpen = $state(false);
	let previewSide = $state<PassengerDocumentSide>('front');
	const previewUrl = $derived(previewSide === 'front' ? frontPreview : backPreview);
	const previewLabel = $derived(previewSide === 'front' ? 'Front' : 'Back');

	function showPreview(side: PassengerDocumentSide): void {
		previewSide = side;
		previewOpen = true;
	}

	$effect(() => {
		const file = row.front;
		if (!file) {
			frontPreview = null;
			return;
		}
		const url = URL.createObjectURL(file);
		frontPreview = url;
		return () => URL.revokeObjectURL(url);
	});

	$effect(() => {
		const file = row.back;
		if (!file) {
			backPreview = null;
			return;
		}
		const url = URL.createObjectURL(file);
		backPreview = url;
		return () => URL.revokeObjectURL(url);
	});
</script>

{#snippet infoHint(label: string, text: string)}
	<Tooltip.Provider delayDuration={100}>
		<Tooltip.Root>
			<Tooltip.Trigger>
				{#snippet child({ props })}
					<Button
						{...props}
						type="button"
						variant="ghost"
						size="icon-xs"
						class="-my-1 text-muted-foreground"
						aria-label={`About ${label}`}
					>
						<InfoIcon class="size-3.5" />
					</Button>
				{/snippet}
			</Tooltip.Trigger>
			<Tooltip.Content side="top">{text}</Tooltip.Content>
		</Tooltip.Root>
	</Tooltip.Provider>
{/snippet}

{#snippet documentField(side: PassengerDocumentSide, label: string)}
	{@const file = row[side]}
	{@const preview = side === 'front' ? frontPreview : backPreview}
	{@const input = side === 'front' ? frontInput : backInput}
	{@const message = documentErrors[side] ?? errorFor(`documents.${side}`)}
	{@const errorId = `passenger-${index}-documents-${side}-error`}
	<div class="min-w-0">
		<Attachment.Root
			variant="card"
			state={message ? 'error' : file ? 'done' : 'idle'}
			class={disabled ? 'opacity-60' : ''}
		>
			<Attachment.Trigger
				name={`${prefix}.documents.${side}`}
				disabled={disabled}
				aria-label={`${file ? 'Replace' : 'Choose'} ${label.toLowerCase()} image`}
				aria-invalid={message ? 'true' : undefined}
				aria-describedby={message ? errorId : undefined}
				onclick={() => input?.click()}
			/>
			<Attachment.Media variant="id">
				{#if file && preview}
					<img src={preview} alt="" />
				{:else}
					<ImagePlusIcon />
				{/if}
			</Attachment.Media>
			<Attachment.Content>
				<div class="flex items-start justify-between gap-2 px-0.5">
					<div class="min-w-0">
						<Attachment.Title>{file ? file.name : `${label} image`}</Attachment.Title>
						<Attachment.Description>
							{file
								? `${label} · ${formatFileSize(file.size)}`
								: requireDocuments
									? 'Required'
									: 'No image selected'}
						</Attachment.Description>
					</div>
					{#if file}
						<Attachment.Actions class="gap-1">
							<Attachment.Action
								aria-label={`View ${label.toLowerCase()} image`}
								title="View image"
								disabled={disabled}
								onclick={() => showPreview(side)}
							>
								<EyeIcon />
							</Attachment.Action>
							<Attachment.Action
								aria-label={`Replace ${label.toLowerCase()} image`}
								title="Replace image"
								disabled={disabled}
								onclick={() => input?.click()}
							>
								<RefreshCwIcon />
							</Attachment.Action>
							<Attachment.Action
								aria-label={`Delete ${label.toLowerCase()} image`}
								title="Delete image"
								disabled={disabled}
								onclick={() => removeDocument(side)}
							>
								<Trash2Icon />
							</Attachment.Action>
						</Attachment.Actions>
					{/if}
				</div>
			</Attachment.Content>
		</Attachment.Root>
		{#if message}
			<p id={errorId} class="mt-2 text-xs text-destructive">{message}</p>
		{/if}
	</div>
{/snippet}

<div class="space-y-6" role="group" aria-label={panelLabel}>
	<div class="grid gap-4 sm:grid-cols-2">
		<h3 class="text-sm font-semibold sm:col-span-2">Personal details</h3>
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
			<Select.Root
				type="single"
				value={row.gender}
				onValueChange={(next) => {
					row.gender = next ?? '';
					onclearerror?.(`${prefix}.gender`);
				}}
			>
				<Select.Trigger
					id="passenger-{index}-gender"
					name="{prefix}.gender"
					class="w-full"
					{disabled}
					aria-required="true"
					aria-invalid={errorFor('gender') ? 'true' : undefined}
					aria-describedby={errorFor('gender')
						? `passenger-${index}-gender-error`
						: undefined}
				>
					<span
						data-slot="select-value"
						class="truncate {row.gender === '' ? 'text-muted-foreground' : ''}"
					>
						{genderLabel}
					</span>
				</Select.Trigger>
				<Select.Content>
					<Select.Item value="" label="Select gender">Select gender</Select.Item>
					{#each Object.entries(genderLabels) as [value, label] (value)}
						<Select.Item {value} {label}>{label}</Select.Item>
					{/each}
				</Select.Content>
			</Select.Root>
			<Field.Error
				id="passenger-{index}-gender-error"
				errors={errorFor('gender') ? [{ message: errorFor('gender') }] : []}
			/>
		</Field.Field>

		<Field.Field data-invalid={errorFor('birth_year') ? 'true' : undefined}>
			<Field.Label for="passenger-{index}-birth-year">Year of birth</Field.Label>
			<Input
				id="passenger-{index}-birth-year"
				name="{prefix}.birth_year"
				type="number"
				min="1900"
				max={new Date().getFullYear()}
				step="1"
				inputmode="numeric"
				placeholder="e.g. 1990"
				value={row.birth_year}
				oninput={(event) => (row.birth_year = event.currentTarget.value)}
				required
				{disabled}
				aria-invalid={errorFor('birth_year') ? 'true' : undefined}
				aria-describedby={errorFor('birth_year')
					? `passenger-${index}-birth-year-error`
					: undefined}
			/>
			<Field.Error
				id="passenger-{index}-birth-year-error"
				errors={errorFor('birth_year') ? [{ message: errorFor('birth_year') }] : []}
			/>
		</Field.Field>

		<Field.Field data-invalid={errorFor('pax_category') ? 'true' : undefined}>
			<div class="flex items-center gap-1">
				<Field.Label for="passenger-{index}-pax-category">Passenger category</Field.Label>
				{#if isSenior}
					{@render infoHint('Passenger category', 'Set automatically for age 60 and above.')}
				{/if}
			</div>
			<Select.Root
				type="single"
				value={row.pax_category}
				onValueChange={(next) => {
					const category = next ?? '';
					if (category === 'children' && childrenFull && row.pax_category !== 'children') return;
					if (category === 'senior_citizen' && seniorUnavailable) return;
					row.pax_category = category;
					onclearerror?.(`${prefix}.pax_category`);
				}}
			>
				<Select.Trigger
					id="passenger-{index}-pax-category"
					name="{prefix}.pax_category"
					class="w-full"
					disabled={disabled || isSenior}
					aria-required="true"
					aria-invalid={errorFor('pax_category') ? 'true' : undefined}
					aria-describedby={errorFor('pax_category')
						? `passenger-${index}-pax-category-error`
						: undefined}
				>
					<span
						data-slot="select-value"
						class="truncate {row.pax_category === '' ? 'text-muted-foreground' : ''}"
					>
						{paxCategoryLabel}
					</span>
				</Select.Trigger>
				<Select.Content>
					{#each Object.entries(paxCategoryLabels) as [value, label] (value)}
						<Select.Item
							{value}
							{label}
							disabled={(value === 'children' &&
								childrenFull &&
								row.pax_category !== 'children') ||
								(value === 'senior_citizen' && seniorUnavailable)}
						>
							{label}
						</Select.Item>
					{/each}
				</Select.Content>
			</Select.Root>
			<Field.Error
				id="passenger-{index}-pax-category-error"
				errors={errorFor('pax_category') ? [{ message: errorFor('pax_category') }] : []}
			/>
		</Field.Field>
	</div>

	<div class="grid gap-4 border-t border-border/60 pt-5 sm:grid-cols-2">
		<h3 class="text-sm font-semibold sm:col-span-2">Travel documents</h3>
		<Field.Field data-invalid={errorFor('tourist_type') ? 'true' : undefined}>
			<Field.Label for="passenger-{index}-tourist-type">Tourist type</Field.Label>
			<Select.Root
				type="single"
				value={row.tourist_type}
				onValueChange={(next) => {
					row.tourist_type = next ?? '';
					onclearerror?.(`${prefix}.tourist_type`);
					if (next === 'INDIA_SAARC_OCI') {
						row.nationality = 'India';
						if (row.id_type !== 'AADHAAR') {
							row.id_value = '';
							row.id_type = 'AADHAAR';
						}
						onclearerror?.(`${prefix}.nationality`);
						onclearerror?.(`${prefix}.id_type`);
						onclearerror?.(`${prefix}.id_value`);
					}
				}}
			>
				<Select.Trigger
					id="passenger-{index}-tourist-type"
					name="{prefix}.tourist_type"
					class="w-full"
					{disabled}
					aria-required="true"
					aria-invalid={errorFor('tourist_type') ? 'true' : undefined}
					aria-describedby={errorFor('tourist_type')
						? `passenger-${index}-tourist-type-error`
						: undefined}
				>
					<span
						data-slot="select-value"
						class="truncate {row.tourist_type === '' ? 'text-muted-foreground' : ''}"
					>
						{touristTypeLabel}
					</span>
				</Select.Trigger>
				<Select.Content>
					<Select.Item value="" label="Select tourist type">Select tourist type</Select.Item>
					{#each Object.entries(touristTypeLabels) as [value, label] (value)}
						<Select.Item {value} {label}>{label}</Select.Item>
					{/each}
				</Select.Content>
			</Select.Root>
			<Field.Error
				id="passenger-{index}-tourist-type-error"
				errors={errorFor('tourist_type') ? [{ message: errorFor('tourist_type') }] : []}
			/>
		</Field.Field>

		<FormCombobox
			id="passenger-{index}-nationality"
			name="{prefix}.nationality"
			label="Nationality"
			options={nationalityOptions}
			bind:value={row.nationality}
			placeholder="Select nationality"
			searchPlaceholder="Search nationalities…"
			emptyText="No nationality found."
			{disabled}
			required
			invalid={errorFor('nationality') !== undefined}
			errors={[{ message: errorFor('nationality') }]}
			onSelect={(value) => {
				onclearerror?.(`${prefix}.nationality`);
				if (value !== 'India') {
					if (row.id_type !== 'PASSPORT') row.id_value = '';
					row.id_type = 'PASSPORT';
					onclearerror?.(`${prefix}.id_type`);
					onclearerror?.(`${prefix}.id_value`);
				}
			}}
		/>

		<Field.Field data-invalid={errorFor('id_type') ? 'true' : undefined}>
			<Field.Label for="passenger-{index}-id-type">ID type</Field.Label>
			<Select.Root
				type="single"
				value={row.id_type}
				onValueChange={(next) => {
					const idType = next ?? '';
					if (idType !== row.id_type) row.id_value = '';
					row.id_type = idType;
					onclearerror?.(`${prefix}.id_type`);
					onclearerror?.(`${prefix}.id_value`);
				}}
			>
				<Select.Trigger
					id="passenger-{index}-id-type"
					name="{prefix}.id_type"
					class="w-full"
					disabled={disabled || nonIndian}
					aria-required="true"
					aria-invalid={errorFor('id_type') ? 'true' : undefined}
					aria-describedby={errorFor('id_type')
						? `passenger-${index}-id-type-error`
						: undefined}
				>
					<span
						data-slot="select-value"
						class="truncate {row.id_type === '' ? 'text-muted-foreground' : ''}"
					>
						{idTypeLabel}
					</span>
				</Select.Trigger>
				<Select.Content>
					<Select.Item value="" label="Select ID type">Select ID type</Select.Item>
					{#each idOptions as value (value)}
						<Select.Item {value} label={idTypeLabels[value]}>{idTypeLabels[value]}</Select.Item>
					{/each}
				</Select.Content>
			</Select.Root>
			<Field.Error
				id="passenger-{index}-id-type-error"
				errors={errorFor('id_type') ? [{ message: errorFor('id_type') }] : []}
			/>
		</Field.Field>

		<Field.Field data-invalid={idValueErrorMessage ? 'true' : undefined}>
			<div class="flex items-center gap-1">
				<Field.Label for="passenger-{index}-id-value">ID value</Field.Label>
				{@render infoHint('ID value', idSpec?.hint ?? 'Select an ID type first.')}
			</div>
			<InputGroup.Root class="w-full">
				<InputGroup.Input
					id="passenger-{index}-id-value"
					name="{prefix}.id_value"
					value={row.id_value}
					oninput={(event) => {
						row.id_value = normalizeIdValue(row.id_type, event.currentTarget.value);
						onclearerror?.(`${prefix}.id_value`);
					}}
					placeholder={idSpec?.placeholder ?? 'Select ID type first'}
					autocomplete="off"
					inputmode={idSpec?.inputMode ?? 'text'}
					disabled={disabled || !idSpec}
					required={requireIdValue}
					aria-required={requireIdValue ? 'true' : undefined}
					aria-invalid={idValueErrorMessage ? 'true' : undefined}
					aria-describedby={idValueErrorMessage
						? `passenger-${index}-id-value-error`
						: undefined}
				/>
				{#if idSpec}
					<InputGroup.Addon align="inline-end">
						<span class="text-xs tabular-nums">
							{row.id_value.length}/{idSpec.maxLength}
						</span>
					</InputGroup.Addon>
				{/if}
			</InputGroup.Root>
			<Field.Error
				id="passenger-{index}-id-value-error"
				errors={idValueErrorMessage ? [{ message: idValueErrorMessage }] : []}
			/>
		</Field.Field>

		<Field.Field class="sm:col-span-2">
			<div class="flex items-center gap-1">
				<Field.Label>ID images</Field.Label>
				{@render infoHint(
					'ID images',
					requireDocuments
						? 'Required. Attach a clear JPEG or PNG between 30 KB and 2 MB for each side.'
						: 'Optional. JPEG or PNG between 30 KB and 2 MB per image.'
				)}
			</div>
			<div class="grid gap-3 sm:grid-cols-2">
				{@render documentField('front', 'Front')}
				{@render documentField('back', 'Back')}
			</div>
		</Field.Field>
		<input
			id="passenger-{index}-documents-front"
			bind:this={frontInput}
			class="sr-only"
			type="file"
			accept="image/jpeg,image/png"
			tabindex="-1"
			aria-hidden="true"
			onchange={(event) => chooseDocument(event, 'front')}
		/>
		<input
			id="passenger-{index}-documents-back"
			bind:this={backInput}
			class="sr-only"
			type="file"
			accept="image/jpeg,image/png"
			tabindex="-1"
			aria-hidden="true"
			onchange={(event) => chooseDocument(event, 'back')}
		/>

		<Dialog.Root bind:open={previewOpen}>
			<Dialog.Content class="sm:max-w-2xl">
				<Dialog.Header>
					<Dialog.Title>
						{previewLabel} image · {row.name.trim() || `PAX ${index + 1}`}
					</Dialog.Title>
				</Dialog.Header>
				{#if previewUrl}
					<img
						src={previewUrl}
						alt={`${previewLabel} identity image`}
						class="max-h-[70vh] w-full rounded-lg border object-contain"
					/>
				{/if}
			</Dialog.Content>
		</Dialog.Root>
	</div>
</div>
