// ESLint for the Android shell's TypeScript and scripts (#410): the recommended sets of ESLint and typescript-eslint,
// as the web app has them (apps/web/eslint.config.js; this package has no Svelte). `make lint` runs it.
import js from '@eslint/js';
import { defineConfig } from 'eslint/config';
import globals from 'globals';
import ts from 'typescript-eslint';

export default defineConfig(
	{
		// Gradle's project and Capacitor's copies (android/), the built first-run screen (www/).
		ignores: ['android/', 'www/', 'dist/']
	},
	js.configs.recommended,
	ts.configs.recommended,
	{
		languageOptions: {
			globals: { ...globals.browser, ...globals.node }
		},
		rules: {
			// The same options as the web app: a leading underscore marks a deliberately unused name.
			'@typescript-eslint/no-unused-vars': [
				'error',
				{
					argsIgnorePattern: '^_',
					varsIgnorePattern: '^_',
					caughtErrorsIgnorePattern: '^_',
					destructuredArrayIgnorePattern: '^_',
					ignoreRestSiblings: true
				}
			]
		}
	}
);
