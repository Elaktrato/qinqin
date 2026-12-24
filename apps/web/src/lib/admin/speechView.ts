// Server admin → Natural voice (docs/contracts/speech/fetch.json `speech`): the words for the engine, the secret and each
// language's state. The engine's reason and the secret's state are codes; the page never shows a server sentence.
import type { SpeechAdmin, SpeechAdminLanguage, SpeechEngineInfo } from '#lib/api/adminSpeech.ts';
import { t } from '#lib/i18n/index.ts';

/** engineMissingText: why the engine is not usable, for the reasons other than `missing` (which has its own rich text). */
export function engineMissingText(reason: string): string {
	return reason === 'protocol' ? t('admin.speech.engineProtocol') : t('admin.speech.engineFailed');
}

/** engineLine: the engine this server found ("protocol 2 · ONNX Runtime 1.30.0 · jpreprocess 0.17.0 · espeak-ng 1.52.0"). */
export function engineLine(engine: SpeechEngineInfo): string {
	return t('admin.speech.engineFound', {
		protocol: engine.protocol,
		ort: engine.ortVersion || '–',
		jpreprocess: engine.jpreprocess || '–',
		espeak: engine.espeak || '–'
	});
}

/** secretText: QINQIN_SECRET missing or invalid turns the natural voice off. */
export function secretText(secret: SpeechAdmin['secret']): string {
	return secret === 'invalid' ? t('admin.speech.secretInvalid') : t('admin.speech.secretMissing');
}

/** languageLine: one language's state in words ("Installed · engine present · running"). */
export function languageLine(lang: SpeechAdminLanguage, engine: SpeechEngineInfo): string {
	return [
		lang.installed ? t('admin.speech.lang.installed') : t('admin.speech.lang.notInstalled'),
		lang.engine
			? t('admin.speech.lang.engine')
			: engine.available
				? t('admin.speech.lang.engineUnusable')
				: t('admin.speech.lang.noEngine'),
		lang.process === 'running' ? t('admin.speech.lang.running') : t('admin.speech.lang.idle')
	].join(' · ');
}
