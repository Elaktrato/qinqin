// A Chinese exam in the learner's script (#659): exam packs are written in simplified characters, as the HSK is. A
// learner whose workspace reads traditional (the `script` setting, lib/languages/hanScript.ts) gets the drawn
// questions, their explanations and the paper's instructions converted when the exam starts, the same way the course
// converts its content, so the exam's event keeps what they saw. A typed answer counts in either script: its accepted
// answers get their other forms too, the learner's own first. When the converter cannot load (offline before it was
// ever fetched), the exam stays as written.

import { convertText, prepareVariant } from '#lib/features/reader/variants.ts';
import { hasHanScript, type HanScript } from '#lib/languages/hanScript.ts';
import type { ExamItem, ExamQuestion } from './pack';
import { plainText } from './stem';

const GROUP = /(\{[^{}|]+\|[^{}|]+\})/;

/**
 * rubyAware converts a text whose words carry their pinyin (`{只|zhī}`) as the plain text converts, so a phrase across
 * groups (一只 → 一隻) reads right, and puts the converted characters back into the groups.
 */
export function rubyAware(to: (text: string) => string): (text: string) => string {
	return (text) => {
		if (!GROUP.test(text)) return to(text);
		const plain = plainText(text);
		const chars = [...to(plain)];
		if (chars.length !== [...plain].length)
			return text
				.split(GROUP)
				.map((p) => (GROUP.test(p) ? p.replace(/^\{([^|]+)/, (_, w: string) => `{${to(w)}`) : to(p)))
				.join('');
		let i = 0;
		return text
			.split(GROUP)
			.map((part) => {
				const g = /^\{([^{}|]+)\|([^{}|]+)\}$/.exec(part);
				const n = [...(g ? g[1] : part)].length;
				const piece = chars.slice(i, i + n).join('');
				i += n;
				return g ? `{${piece}|${g[2]}}` : piece;
			})
			.join('');
	};
}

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
			explanation: convertTexts(q.explanation, to),
			...(accept !== undefined ? { accept } : {})
		};
	};
	if (!all) return { ...item, questions: item.questions.map(question) };
	return {
		...item,
		texts: item.texts.map((x) => ({
			...x,
			text: to(x.text),
			...(x.label !== undefined ? { label: to(x.label) } : {})
		})),
		...(item.bank !== undefined ? { bank: item.bank.map(to) } : {}),
		questions: item.questions.map(question)
	};
}

/** Every text of a per-language map converted (an English explanation quotes characters; Latin text stays as is). */
function convertTexts(texts: Record<string, string>, to: (text: string) => string): Record<string, string> {
	return Object.fromEntries(Object.entries(texts).map(([k, v]) => [k, to(v)]));
}

/** The exam's items, and its instructions per question type, as a learner of the language who reads `script` sees them. */
export interface ScriptedExam {
	items: ExamItem[];
	instructions: Record<string, Record<string, string>>;
}

/** scriptedExam: the drawn items and the paper's instructions for a learner of `language` who reads `script`. */
export async function scriptedExam(exam: ScriptedExam, language: string, script: HanScript): Promise<ScriptedExam> {
	if (!hasHanScript(language)) return exam;
	try {
		await prepareVariant('traditional');
	} catch {
		return exam;
	}
	const to = (text: string) => convertText(text, 'traditional');
	const all = script === 'traditional';
	return {
		items: exam.items.map((it) => convertItem(it, rubyAware(to), all)),
		instructions: all
			? Object.fromEntries(Object.entries(exam.instructions).map(([k, v]) => [k, convertTexts(v, to)]))
			: exam.instructions
	};
}

/** scriptedItems: the drawn items for a learner of `language` who reads `script`. */
export async function scriptedItems(items: ExamItem[], language: string, script: HanScript): Promise<ExamItem[]> {
	return (await scriptedExam({ items, instructions: {} }, language, script)).items;
}
