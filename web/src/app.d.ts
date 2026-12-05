// See https://svelte.dev/docs/kit/types#app.d.ts
declare global {
	namespace App {
		interface Error {
			message: string;
			// The heading of the error page, like the HTML error pages.
			title?: string;
		}
		interface PageData {
			// The page heading in the document title.
			title?: string;
		}
	}
}

export {};
