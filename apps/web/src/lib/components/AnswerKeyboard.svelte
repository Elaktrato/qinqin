<script lang="ts">
	// The on-screen keyboard under an answer field (#712, Russian plan R11): the language's keys
	// (lib/languages/screenKeyboard.ts) in the order the workspace chose, with the order as a toggle key ("Phonetic":
	// ЯВЕРТЫ instead of ЙЦУКЕН). Shown by the typed answers of reverse, cloze and dictation cards, the scripts trainer's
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
</script>

<div class="answer-keyboard" data-testid="screen-keyboard">
	<ScreenKeyboard
		label={t('common.keyboard.name', { language: languageLabel(keyboard.language) })}
		rows={keyboard.rows}
		{target}
		lang={keyboard.language}
		{disabled}
		alternate={{
			label: t('common.keyboard.phonetic'),
			pressed: keyboard.order === 'phonetic',
			onchange: (pressed) => keyboard.setOrder(pressed ? 'phonetic' : 'standard')
		}}
		{enter}
	/>
</div>

<style>
	.answer-keyboard {
		width: 100%;
	}
</style>
