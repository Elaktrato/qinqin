// The study text of the theme editor's preview (#311): a word and a sentence in Chinese, the same in every interface
// language (it is sample study text, not interface text). `mark` names the reader's word marks the preview shows.
export const SAMPLE_WORD = '学习';

export const SAMPLE_SENTENCE: readonly { text: string; mark?: 'new' | 'selected' | 'learning' | 'highlight' }[] = [
	{ text: '我每天在' },
	{ text: '图书馆', mark: 'new' },
	{ text: '学习', mark: 'selected' },
	{ text: '中文', mark: 'learning' },
	{ text: '，' },
	{ text: '老师很好', mark: 'highlight' },
	{ text: '。' }
];
