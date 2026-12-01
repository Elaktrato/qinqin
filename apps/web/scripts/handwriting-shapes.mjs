// The shape string of a character (contract 69, docs/contracts/handwriting/README.md): the reference the Go
// (strokes.EncodeShape) and TypeScript (lib/handwriting/shapes.ts) encoders are checked against through the fixtures,
// also used by the e2e specs to serve stroke shapes. Plain JavaScript, no dependencies.

export const POINTS = 6;
export const ALPHABET = 'ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789-_';
const STEPS = ALPHABET.length - 1;

function resample(ps, n) {
	const d = (a, b) => Math.sqrt((a.x - b.x) * (a.x - b.x) + (a.y - b.y) * (a.y - b.y));
	let total = 0;
	for (let i = 1; i < ps.length; i++) total += d(ps[i - 1], ps[i]);
	if (ps.length === 1 || total === 0) return Array.from({ length: n }, () => ({ ...ps[0] }));
	const step = total / (n - 1);
	const res = [{ ...ps[0] }];
	let seg = 1;
	let at = 0;
	for (let k = 1; k < n - 1; k++) {
		const target = k * step;
		while (seg < ps.length - 1 && at + d(ps[seg - 1], ps[seg]) < target) {
			at += d(ps[seg - 1], ps[seg]);
			seg++;
		}
		const a = ps[seg - 1];
		const b = ps[seg];
		const l = d(a, b);
		const t = l === 0 ? 0 : Math.min(1, Math.max(0, (target - at) / l));
		res.push({ x: a.x + (b.x - a.x) * t, y: a.y + (b.y - a.y) * t });
	}
	res.push({ ...ps[ps.length - 1] });
	return res;
}

const quant = (v) => ALPHABET[Math.floor(Math.min(1, Math.max(0, v)) * STEPS + 0.5)];

/** encodeShape: the medians of one character (1024 box, y up) as its shape string. */
export function encodeShape(medians) {
	return medians
		.map((m) =>
			resample(
				m.map(([x, y]) => ({ x: x / 1024, y: (900 - y) / 1024 })),
				POINTS
			)
				.map((p) => quant(p.x) + quant(p.y))
				.join('')
		)
		.join('');
}
