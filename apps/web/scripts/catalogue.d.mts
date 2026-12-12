// Types for catalogue.mjs (the web catalogue on disk and its build plugin, #477).
import type { Plugin } from 'vite';

export const MESSAGES_DIR: string;
export function readCatalogue(path: string): Record<string, string>;
export function readLanguage(lang: string): Record<string, string>;
export function cataloguePlugin(): Plugin;
export function catalogueModule(dir: string): string;
