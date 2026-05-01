
// this file is generated — do not edit it


declare module "svelte/elements" {
	export interface HTMLAttributes<T> {
		'data-sveltekit-keepfocus'?: true | '' | 'off' | undefined | null;
		'data-sveltekit-noscroll'?: true | '' | 'off' | undefined | null;
		'data-sveltekit-preload-code'?:
			| true
			| ''
			| 'eager'
			| 'viewport'
			| 'hover'
			| 'tap'
			| 'off'
			| undefined
			| null;
		'data-sveltekit-preload-data'?: true | '' | 'hover' | 'tap' | 'off' | undefined | null;
		'data-sveltekit-reload'?: true | '' | 'off' | undefined | null;
		'data-sveltekit-replacestate'?: true | '' | 'off' | undefined | null;
	}
}

export {};


declare module "$app/types" {
	type MatcherParam<M> = M extends (param : string) => param is (infer U extends string) ? U : string;

	export interface AppTypes {
		RouteId(): "/" | "/project" | "/project/[id]";
		RouteParams(): {
			"/project/[id]": { id: string }
		};
		LayoutParams(): {
			"/": { id?: string };
			"/project": { id?: string };
			"/project/[id]": { id: string }
		};
		Pathname(): "/" | `/project/${string}` & {};
		ResolvedPathname(): `${"" | `/${string}`}${ReturnType<AppTypes['Pathname']>}`;
		Asset(): "/favicon.png" | "/pdfjs/pdf.global.js" | "/pdfjs/pdf.legacy.min.js" | "/pdfjs/pdf.min.mjs" | "/pdfjs/pdf.worker.legacy.min.js" | "/pdfjs/pdf.worker.min.mjs" | "/svelte.svg" | "/tauri.svg" | "/vite.svg" | string & {};
	}
}