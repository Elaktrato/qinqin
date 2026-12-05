// The frame page: the reader's lookup popups (lib/features/reader/addon/frame.ts).
import '../../web/src/app.css';
import '#lib/fonts/hanzi.css';
import { startFrame } from '#lib/features/reader/addon/index.ts';
import { webExtension } from './browser';

void startFrame(webExtension(), document.getElementById('app')!, window);
