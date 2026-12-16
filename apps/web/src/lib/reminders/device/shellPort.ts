// The Android shell's notification module as the reminders' device port (#137, #36): the one adapter between
// lib/native/notifications (one notification at a time) and the scheduler's batch interface.
import { t } from '#lib/i18n/index.ts';
import {
	cancelAllNotifications,
	notificationPermission,
	replaceAllNotifications,
	requestNotificationPermission,
	scheduleNotification
} from '#lib/native/notifications.ts';
import type { DevicePort } from './port';

const CHANNEL_ID = 'reminders';

const channel = (): { id: string; name: string } => ({
	id: CHANNEL_ID,
	name: t('settings.reminders.channels.device.label')
});

export const shellPort: DevicePort = {
	permissionStatus: () => notificationPermission(),
	requestPermission: () => requestNotificationPermission(),
	async schedule(items) {
		const ch = channel();
		for (const n of items) await scheduleNotification({ ...n, channel: ch });
	},
	// One bridge call that touches only what changed (#594). An app from before it cancels everything (the shown
	// notifications too) and schedules one at a time, as every replan did then.
	async replaceAll(items) {
		const ch = channel();
		const result = await replaceAllNotifications(items.map((n) => ({ ...n, channel: ch })));
		if (result === 'failed') throw new Error('the device notifications could not be replaced');
		if (result === 'replaced') return;
		await cancelAllNotifications();
		for (const n of items) await scheduleNotification({ ...n, channel: ch });
	},
	cancelAll: () => cancelAllNotifications()
};
