// Types for sw-catalogues.mjs (the catalogue chunk of each interface language, for the service worker).
import type { Plugin } from 'vite';

export const CATALOGUE_FILES_ID: string;
export function catalogueFiles(manifest: Record<string, { file?: string }>): Record<string, string>;
export function incompleteLanguages(langs: readonly string[], dir?: string): string[];
export function swCataloguesPlugin(): Plugin;
