// Which of the four face tints a person gets (v0.11.0 design §5 "four tint pairs per theme", #355): a small stable
// hash of the name, so the same person keeps the same tint on every screen and device.

/** faceTint: 0–3 from the name (code points summed with a multiplier; an empty name is 0). */
export function faceTint(name: string): number {
	let h = 0;
	for (const ch of name.trim().toLocaleLowerCase()) h = (h * 31 + (ch.codePointAt(0) ?? 0)) >>> 0;
	return h % 4;
}
