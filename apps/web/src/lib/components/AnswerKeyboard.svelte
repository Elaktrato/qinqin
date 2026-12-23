<script lang="ts">
	// The on-screen keyboard under an answer field (#712, Russian plan R11): the language's keys
	// (lib/languages/screenKeyboard.ts) in the order the workspace chose, with the order as a toggle key ("Phonetic":
	// ЯВЕРТЫ instead of ЙЦУКЕН), or, for a layout with a Shift key (Korean 2-set, plan K11), Shift as the toggle key
	// (one press: it lets go after the next letter) and the jamo joined into syllable blocks. Shown by the typed answers of reverse, cloze and dictation cards, the scripts trainer's
	// Type mode and Search while `keyboard.on` (lib/languages/useScreenKeyboard.svelte.ts has the pattern).
	//
	// API: <AnswerKeyboard keyboard target disabled? enter? />
	//   keyboard  the field's useScreenKeyboard() view
	//   target    the field's <input> (Field's bound `element`)
	//   disabled  every key off (the answer is in)
	//   enter     an Enter key: { label, run } (Search submits with it; cards have their docked Check)
	import { t } from '#lib/i18n/index.ts';
	import { languageLabel } from '#lib/languages/index.ts';
	import type { ScreenKeyboardView } from '#lib/languages/useScreenKeyboard.svelte.ts';
	import ScreenKeyboard from '#lib/ui/ScreenKeyboard.svelte';
	import { addJamo, backJamo, isJamoKey } from '#lib/languages/hangulInput.ts';

	let {
		keyboard,
		target,
		disabled = false,
		enter
	}: {
		keyboard: ScreenKeyboardView;
		target: HTMLInputElement | HTMLTextAreaElement | null | undefined;
		disabled?: boolean;
		enter?: { label: string; run: () => void };
	} = $props();

	let shift = $state(false);
	const shifted = $derived(keyboard.shifted);
	const hangul = {
		add: (last: string | null, key: string) => (isJamoKey(key) ? addJamo(last, key) : null),
		back: backJamo
	};
	const alternate = $derived(
		shifted !== null
			? { label: t('common.keyboard.shift'), pressed: shift, onchange: (pressed: boolean) => (shift = pressed) }
			: keyboard.hasPhonetic
				? {
						label: t('common.keyboard.phonetic'),
						pressed: keyboard.order === 'phonetic',
						onchange: (pressed: boolean) => keyboard.setOrder(pressed ? 'phonetic' : 'standard')
					}
				: undefined
	);
</script>

<div class="answer-keyboard" data-testid="screen-keyboard">
	<ScreenKeyboard
		label={t('common.keyboard.name', { language: languageLabel(keyboard.language) })}
		rows={shift && shifted !== null ? shifted : keyboard.rows}
		{target}
		lang={keyboard.language}
		{disabled}
		{alternate}
		{enter}
		compose={keyboard.compose === 'hangul' ? hangul : undefined}
		onchar={() => (shift = false)}
	/>
</div>

<style>
	.answer-keyboard {
		width: 100%;
	}
</style>
