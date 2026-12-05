import { createFormCreator } from '@tanstack/svelte-form';
import FormAttachment from './form-attachment.svelte';
import FormCheckbox from './form-checkbox.svelte';
import FormInput from './form-input.svelte';
import FormInputGroup from './form-input-group.svelte';
import FormInputGroupInput from './form-input-group-input.svelte';
import FormInputGroupSpinner from './form-input-group-spinner.svelte';
import FormInputGroupTextarea from './form-input-group-textarea.svelte';
import FormSelect from './form-select.svelte';
import FormTextarea from './form-textarea.svelte';

export const { createAppForm, getFormType } = createFormCreator({
	fieldComponents: {
		Attachment: FormAttachment,
		Checkbox: FormCheckbox,
		Input: FormInput,
		InputGroup: FormInputGroup,
		InputGroupInput: FormInputGroupInput,
		InputGroupSpinner: FormInputGroupSpinner,
		InputGroupTextarea: FormInputGroupTextarea,
		Select: FormSelect,
		Textarea: FormTextarea
	},
	formComponents: {}
});
