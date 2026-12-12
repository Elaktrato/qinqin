// The repository's Prettier settings (/.prettierrc.json, #410) plus the Svelte plugin, which only this package installs.
// The add-on (apps/extension) and the Android shell use /.prettierrc.json directly. `make format-check` runs it.
import * as svelte from 'prettier-plugin-svelte';
import base from '../../.prettierrc.json' with { type: 'json' };

export default {
	...base,
	// The plugin as a module, not a name: Prettier resolves names from the directory it runs in (the repository root).
	plugins: [svelte],
	overrides: [{ files: '*.svelte', options: { parser: 'svelte' } }]
};
