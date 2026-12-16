// Character origins (#230, contract 74, docs/contracts/origins/): an entry's origin (GET
// /api/entries/{id}/origin, signed in) and the installed packs' credits (GET /api/origin-packs, public). Historical
// forms (#312, contract 189, docs/contracts/glyph-forms/): GET /api/entries/{id}/glyph-forms and /api/glyph-form-packs.
import { api } from './client';
import { decodeOriginAnswer, type EntryOrigin } from '#lib/origins/answer.ts';
import { decodeGlyphForms, type GlyphForm } from '#lib/origins/glyphForms.ts';

/** getEntryOrigin is the entry's origin, or null when it has none (or the answer is malformed). */
export async function getEntryOrigin(entryId: number): Promise<EntryOrigin | null> {
	return decodeOriginAnswer(await api<unknown>(`/api/entries/${entryId}/origin`));
}

/** One installed origins pack with the credits the Sources page shows. */
export interface OriginPack {
	packId: string;
	name: string;
	version: string;
	language: string;
	license: string;
	attribution: string;
	notice: string;
}

/** getOriginPacks lists the installed character origin packs (public). */
export function getOriginPacks(): Promise<OriginPack[]> {
	return api<OriginPack[], 'GET /api/origin-packs'>('/api/origin-packs', { auth: false });
}

/** getEntryGlyphForms is the entry's historical forms (#312), oldest script first; [] when it has none. */
export async function getEntryGlyphForms(entryId: number): Promise<GlyphForm[]> {
	return decodeGlyphForms(await api<unknown>(`/api/entries/${entryId}/glyph-forms`));
}

/** One installed glyph-forms pack with the credits the Sources page shows. */
export interface GlyphFormPack {
	packId: string;
	name: string;
	version: string;
	license: string;
	attribution: string;
	notice: string;
	forms: number;
	characters: number;
}

/** getGlyphFormPacks lists the installed historical-forms packs (public). */
export function getGlyphFormPacks(): Promise<GlyphFormPack[]> {
	return api<GlyphFormPack[], 'GET /api/glyph-form-packs'>('/api/glyph-form-packs', { auth: false });
}
