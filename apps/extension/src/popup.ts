// The toolbar panel (#372, lib/features/reader/addon/AddonPopup.svelte), opened from the add-on's button.
import '../../web/src/app.css';
import { startPopup } from '$lib/features/reader/addon/popupPage';
import { webExtension } from './browser';

void startPopup(webExtension(), document.getElementById('app')!, window);
