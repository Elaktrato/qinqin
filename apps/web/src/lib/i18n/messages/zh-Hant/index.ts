// The Traditional Chinese (Taiwan) catalogue (#477): every key-area file of this folder merged into one flat catalogue. ../../index.ts
// loads it lazily, so the whole language is one chunk. A new language copies this file into its folder.
const areas = import.meta.glob<Readonly<Record<string, string>>>('./*.json', { eager: true, import: 'default' });

export default Object.assign({}, ...Object.values(areas)) as Readonly<Record<string, string>>;
