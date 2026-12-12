// The speaking lab's entry (#213): the app's CSS and a built-in theme (Day, or Night when the system is dark),
// then the lab. Developer-only; never part of the app build.
import { mount } from 'svelte';
import '../src/app.css';
import { cssVariables, derive } from '#lib/theme/derive.ts';
import type { Theme } from '#lib/theme/types.ts';
import SpeakingLab from '#lib/testing/SpeakingLab.svelte';
import themes from '../../../server/internal/themes/builtin/catppuccin/themes.json';

const dark = matchMedia('(prefers-color-scheme: dark)').matches;
const theme = (themes as Theme[]).find((t) => t.id === (dark ? 'catppuccin-mocha' : 'catppuccin-latte'))!;
for (const [k, v] of Object.entries(cssVariables(theme, derive(theme, null))))
	document.documentElement.style.setProperty(k, v);
document.documentElement.style.colorScheme = theme.scheme;

mount(SpeakingLab, { target: document.getElementById('lab')! });
