// The drawn sizes of a face (lib/ui/Face) in CSS pixels: a face stack (xs), the top bar (s), lists (m), the menu
// header (l), a profile header (xl), the settings preview (xxl). frame/avatarImage picks the picture file from them.

export const FACE_PX = { xs: 26, s: 28, m: 32, l: 36, xl: 52, xxl: 96 } as const;

export type FaceSize = keyof typeof FACE_PX;
