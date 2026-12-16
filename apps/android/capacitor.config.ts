import { readFileSync } from 'node:fs';
import { join } from 'node:path';
import type { CapacitorConfig } from '@capacitor/cli';

// appId and appName: identity.json, the single place (a PLACEHOLDER the owner confirms).
const identity = JSON.parse(readFileSync(join(__dirname, 'identity.json'), 'utf8')) as {
	appId: string;
	appName: string;
};

// No `server.url`: the server is the person's own and is entered at run time (MainActivity builds the
// config from the saved address). webDir holds the first-run screen and the built web app (#456; npm run build:web). The CLI reads this
// file (cap sync); the app does not, so run-time options (logging, mixed content, the WebView's background) are
// set in android/app/src/main/java/qinqin/shell/ShellConfig.java.
const config: CapacitorConfig = {
	appId: identity.appId,
	appName: identity.appName,
	webDir: 'www'
};

export default config;
