// The catalogue chunk of each interface language (scripts/sw-catalogues.mjs): `{ de: '/_app/immutable/chunks/x.js' }`.
declare module 'virtual:qinqin-catalogue-files' {
	const files: Readonly<Record<string, string>>;
	export default files;
	/** The languages whose catalogue lacks keys of the English one (the page loads English as their fallback). */
	export const incomplete: readonly string[];
}
