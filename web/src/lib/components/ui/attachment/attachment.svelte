<script lang="ts" module>
	import { tv, type VariantProps } from "tailwind-variants";

	export const attachmentVariants = tv({
		base: "rounded-3xl w-fit focus-within:ring-1 focus-within:ring-ring/30 group/attachment relative flex max-w-full min-w-0 shrink-0 flex-wrap border bg-card text-card-foreground transition-colors has-[>a,>button]:hover:bg-muted/50 data-[state=error]:border-destructive/30 data-[state=idle]:border-dashed",
		variants: {
			variant: {
				default: "",
				card: "rounded-2xl",
			},
			size: {
				default: "gap-2 has-data-[slot=attachment-content]:px-2.5 has-data-[slot=attachment-content]:py-2 has-data-[slot=attachment-media]:p-2 text-sm",
				sm: "gap-2.5 has-data-[slot=attachment-content]:px-2 has-data-[slot=attachment-content]:py-1.5 has-data-[slot=attachment-media]:p-1.5 text-xs",
				xs: "gap-1.5 has-data-[slot=attachment-content]:px-1.5 has-data-[slot=attachment-content]:py-1 has-data-[slot=attachment-media]:p-1 text-xs rounded-2xl",
				card: "gap-2.5 p-2.5 text-sm",
			},
			orientation: {
				horizontal: "min-w-40 items-center",
				vertical: "w-24 has-data-[slot=attachment-content]:w-30 flex-col",
				card: "w-full flex-nowrap flex-col items-stretch",
			},
		},
	});

	export type AttachmentVariant = VariantProps<typeof attachmentVariants>["variant"];
	export type AttachmentSize = VariantProps<typeof attachmentVariants>["size"];
	export type AttachmentOrientation = VariantProps<typeof attachmentVariants>["orientation"];
	export type AttachmentState = "idle" | "uploading" | "processing" | "error" | "done";
</script>

<script lang="ts">
	import { cn, type WithElementRef } from "#lib/utils.js";
	import type { HTMLAttributes } from "svelte/elements";

	let {
		ref = $bindable(null),
		class: className,
		state = "done",
		variant = "default",
		size = "default",
		orientation = "horizontal",
		children,
		...restProps
	}: WithElementRef<HTMLAttributes<HTMLDivElement>> & {
		state?: AttachmentState;
		variant?: AttachmentVariant;
		size?: AttachmentSize;
		orientation?: AttachmentOrientation;
	} = $props();

	const classes = $derived(
		variant === "card"
			? attachmentVariants({ variant, size: "card", orientation: "card" })
			: attachmentVariants({ variant, size, orientation })
	);
</script>

<div
	bind:this={ref}
	data-slot="attachment"
	data-state={state}
	data-variant={variant}
	data-size={size}
	data-orientation={orientation}
	class={cn(classes, className)}
	{...restProps}
>
	{@render children?.()}
</div>
