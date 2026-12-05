// Runs the optimizer and the due-date preview off the main thread.
// Protocol in: {type:'run', data, current?} or {type:'preview', cards,
// reviews, from, to, now}; out: progress, result, preview or error.

import type { ReviewEvent, StudyCard } from '#lib/studycore/types.ts';
import { clockFromRuns, type ClockRun } from '#lib/studycore/studyClock.ts';
import { NO_LIMIT_ROWS, type StudyContext } from '#lib/studycore/studyContext.ts';
import { studyDay, type ZoneChange } from '#lib/time/studyDay.ts';
import type { Dataset } from './dataset';
import { optimize } from './optimize';
import { previewChange } from './preview';

type In =
	| { type: 'run'; data: Dataset; current?: number[] }
	| {
			type: 'preview';
			cards: StudyCard[];
			reviews: ReviewEvent[];
			from: number[];
			to: number[];
			now: number;
			/** The serialisable parts of the StudyContext (the worker rebuilds it). */
			history: ZoneChange[];
			runs: ClockRun[];
			vacationToday: boolean;
	  };

self.onmessage = (event: MessageEvent<In>) => {
	const m = event.data;
	try {
		if (m.type === 'run') {
			const result = optimize(m.data, {
				current: m.current,
				onProgress: (done, total) => self.postMessage({ type: 'progress', done, total })
			});
			self.postMessage({ type: 'result', result });
		} else if (m.type === 'preview') {
			const preview = previewChange({
				cards: m.cards,
				reviews: m.reviews,
				from: m.from,
				to: m.to,
				now: new Date(m.now),
				ctx: {
					day: studyDay(m.history),
					clock: clockFromRuns(m.runs),
					vacationToday: m.vacationToday,
					vacation: [],
					limits: NO_LIMIT_ROWS,
					history: m.history
				} satisfies StudyContext
			});
			self.postMessage({ type: 'preview', preview });
		}
	} catch (e) {
		self.postMessage({ type: 'error', message: e instanceof Error ? e.message : String(e) });
	}
};
