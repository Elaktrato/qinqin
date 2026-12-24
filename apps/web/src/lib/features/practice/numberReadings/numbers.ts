// Korean numbers read aloud (Korean plan K19; docs/contracts/drills/README.md, "Grammar drills"): the Sino-Korean
// numbers (일, 이, 삼 … 십, 백, 천, 만; no 일 before 십, 백, 천 or 만: 십오, 백, 천이백) and the native Korean ones from
// 1 to 99 (하나, 둘 … 열, 스물 … 아흔아홉), whole and in the form they take before a counter (한, 두, 세, 네, 스무: 한 개,
// 스물두 살), and the months, whose 6 and 10 drop a letter (유월, 시월). Pure.

const SINO_DIGITS = ['', '일', '이', '삼', '사', '오', '육', '칠', '팔', '구'];
const SINO_UNITS: [number, string][] = [
	[1000, '천'],
	[100, '백'],
	[10, '십']
];

/** sinoNumber: the Sino-Korean reading of a whole number from 1 to 99 999 999 (2024 → 이천이십사), or null. */
export function sinoNumber(n: number): string | null {
	if (!Number.isInteger(n) || n < 1 || n > 99_999_999) return null;
	const below = (m: number): string => {
		let out = '';
		let rest = m;
		for (const [value, unit] of SINO_UNITS) {
			const d = Math.floor(rest / value);
			if (d > 0) out += (d === 1 ? '' : SINO_DIGITS[d]) + unit;
			rest %= value;
		}
		return out + SINO_DIGITS[rest];
	};
	const man = Math.floor(n / 10_000);
	const rest = n % 10_000;
	return (man === 0 ? '' : (man === 1 ? '' : below(man)) + '만') + below(rest);
}

const NATIVE_ONES = ['', '하나', '둘', '셋', '넷', '다섯', '여섯', '일곱', '여덟', '아홉'];
const NATIVE_TENS = ['', '열', '스물', '서른', '마흔', '쉰', '예순', '일흔', '여든', '아흔'];
/** The forms before a counter, where they differ (하나 → 한, 스물 → 스무 when nothing follows it). */
const BEFORE_COUNTER: Readonly<Record<string, string>> = { 하나: '한', 둘: '두', 셋: '세', 넷: '네' };

/** nativeNumber: the native Korean number from 1 to 99, whole (스물셋) or before a counter (스물세), or null. */
export function nativeNumber(n: number, beforeCounter: boolean): string | null {
	if (!Number.isInteger(n) || n < 1 || n > 99) return null;
	const tens = NATIVE_TENS[Math.floor(n / 10)];
	const ones = NATIVE_ONES[n % 10];
	if (!beforeCounter) return tens + ones;
	if (ones === '') return tens === '스물' ? '스무' : tens;
	return tens + (BEFORE_COUNTER[ones] ?? ones);
}

/** monthName: the name of a month 1 to 12 (삼월, 유월, 시월), or null. */
export function monthName(n: number): string | null {
	if (!Number.isInteger(n) || n < 1 || n > 12) return null;
	if (n === 6) return '유월';
	if (n === 10) return '시월';
	return `${sinoNumber(n)}월`;
}
