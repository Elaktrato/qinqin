// Which file of a profile picture to draw (docs/contracts/auth/avatar.json):
// the 64 px square while it covers the drawn size in device pixels, else the
// 256 px one. Pure: the caller passes the device pixel ratio.

/** The drawn sizes in CSS pixels (lib/ui/Face): a face stack (xs), the top bar (s), lists (m), the menu header (l), a profile header (xl), the settings preview (xxl). */
export const AVATAR_PX = { xs: 26, s: 28, m: 32, l: 36, xl: 52, xxl: 96 } as const;

export type AvatarSize = keyof typeof AVATAR_PX;

const SMALL = 64;

/** avatarSrc: the path of the file to fetch for `url` drawn at `cssPx` on a screen of `dpr`. */
export function avatarSrc(url: string, cssPx: number, dpr: number): string {
	const ratio = Number.isFinite(dpr) && dpr > 0 ? dpr : 1;
	return cssPx * ratio <= SMALL ? `${url}?size=${SMALL}` : url;
}
