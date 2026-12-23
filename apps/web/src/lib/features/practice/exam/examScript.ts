// A Chinese exam in the learner's script (#659): exam packs are written in simplified characters, as the HSK is. A
// learner whose workspace reads traditional (the `script` setting, lib/languages/hanScript.ts) gets the drawn
// questions converted when the exam starts, the same way the course converts its content, so the exam's event keeps
// what they saw. A typed answer counts in either script: its accepted answers get their traditional forms too. When
// the converter cannot load (offline before it was ever fetched), the exam stays as written.

import { convertText, prepareVariant } from '#lib/features/reader/variants.ts';
import { hasHanScript, type HanScript } from '#lib/languages/hanScript.ts';
import type { ExamItem, ExamQuestion } from './pack';

function convertItem(item: ExamItem, to: (text: string) => string, all: boolean): ExamItem {
	const question = (q: ExamQuestion): ExamQuestion => {
		// The learner's own script first: a report shows the first accepted answer as the right one.
		const forms =
			q.accept === undefined
				? undefined
				: all
					? [...q.accept.map(to), ...q.accept]
					: [...q.accept, ...q.accept.map(to)];
		const accept = forms === undefined ? undefined : [...new Set(forms)];
		if (!all) return accept === undefined ? q : { ...q, accept };
		return {
			...q,
			stem: to(q.stem),
			choices: q.choices.map(to),
			...(accept !== undefined ? { accept } : {})
		};
	};
	if (!all) return { ...item, questions: item.questions.map(question) };
	return {
		...item,
		texts: item.texts.map((x) => ({ ...x, text: to(x.text) })),
		...(item.bank !== undefined ? { bank: item.bank.map(to) } : {}),
		questions: item.questions.map(question)
	};
}

/** scriptedItems: the drawn items for a learner of `language` who reads `script`. */
export async function scriptedItems(items: ExamItem[], language: string, script: HanScript): Promise<ExamItem[]> {
	if (!hasHanScript(language)) return items;
	try {
		await prepareVariant('traditional');
	} catch {
		return items;
	}
	const to = (text: string) => convertText(text, 'traditional');
	return items.map((it) => convertItem(it, to, script === 'traditional'));
}
