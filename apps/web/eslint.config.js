// ESLint for the web app and the browser add-on (#410): the recommended sets of ESLint, typescript-eslint and
// eslint-plugin-svelte, nothing added. A rule of those sets that is switched off below is listed, with the reason, in
// the v0.13.0 plan's §7 (docs/superpowers/plans/2026-12-12-v0.13.0-plan.md). `make lint` runs it.
// apps/extension/eslint.config.mjs re-exports this file, so the add-on is linted with these rules from its own folder.
import js from '@eslint/js';
import svelte from 'eslint-plugin-svelte';
import { defineConfig } from 'eslint/config';
import globals from 'globals';
import ts from 'typescript-eslint';

export default defineConfig(
	{
		// Build output and test results (apps/web/.gitignore); node_modules is ignored by default.
		ignores: [
			'build/',
			'.svelte-kit/',
			'dist/',
			'e2e/test-results/',
			'e2e/playwright-report/',
			'e2e/readme-output/'
		]
	},
	js.configs.recommended,
	ts.configs.recommended,
	svelte.configs.recommended,
	{
		languageOptions: {
			globals: { ...globals.browser, ...globals.node }
		},
		rules: {
			// A leading underscore marks a deliberately unused name (a mock's parameter, a key left out of a rest copy).
			'@typescript-eslint/no-unused-vars': [
				'error',
				{
					argsIgnorePattern: '^_',
					varsIgnorePattern: '^_',
					caughtErrorsIgnorePattern: '^_',
					destructuredArrayIgnorePattern: '^_',
					ignoreRestSiblings: true
				}
			],
			// Playwright reads a test's fixtures from its first parameter, which must be a destructuring pattern even
			// when the test uses none (`async ({}, testInfo) => ...`).
			'no-empty-pattern': ['error', { allowObjectPatternsAsParameters: true }],
			// Left off (plan §7, #410): links and goto() without resolve() from $app/paths. The app is served from the
			// server's root and has no paths.base, so resolve() would return its argument unchanged.
			'svelte/no-navigation-without-resolve': 'off',
			// Left off (plan §7, #410): Map, Set, Date and URLSearchParams outside SvelteMap and friends. The state model
			// (docs/architecture/0009) replaces a value rather than mutating it; the findings are working copies and caches.
			'svelte/prefer-svelte-reactivity': 'off',
			// Left off (plan §7, #410): control characters in a regular expression. Every finding is a sanitiser that
			// matches them on purpose (the server's rules for labels, comments, routes and links).
			'no-control-regex': 'off',
			// Left off (plan §7, #410): a string literal in braces in markup. Every finding is a separator or a space
			// that would be trimmed or reflowed as plain text at a tag's edge ({' '}, {' · '}, {', '}).
			'svelte/no-useless-mustaches': 'off'
		}
	},
	{
		// TypeScript inside <script lang="ts"> and in the .svelte.ts rune modules.
		files: ['**/*.svelte', '**/*.svelte.ts', '**/*.svelte.js'],
		languageOptions: {
			parserOptions: {
				parser: ts.parser,
				extraFileExtensions: ['.svelte']
			}
		}
	}
);
