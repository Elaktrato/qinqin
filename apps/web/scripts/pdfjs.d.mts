// Types for pdfjs.mjs (pdf.js copied into the build for the Reader's PDF import, #469).
import type { Plugin } from 'vite';

export const PDFJS_VERSION: string;
export const PDFJS_DIR: string;
export const DECODERS: string[];
export function pdfjsFiles(): { path: string; source: string }[];
export function pdfjsPlugin(): Plugin;
