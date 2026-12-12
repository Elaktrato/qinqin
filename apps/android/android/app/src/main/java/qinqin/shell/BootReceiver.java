package qinqin.shell;

import android.content.BroadcastReceiver;
import android.content.Context;
import android.content.Intent;

/** Alarms do not survive a reboot or an app update: arm the stored, still-future reminders and the widget's again. */
public class BootReceiver extends BroadcastReceiver {
    @Override
    public void onReceive(Context context, Intent intent) {
        String a = intent.getAction();
        if (Intent.ACTION_BOOT_COMPLETED.equals(a) || Intent.ACTION_MY_PACKAGE_REPLACED.equals(a)) {
            Reminders.rearm(context, System.currentTimeMillis());
            // The widget's day-end alarm is gone too (#468): redraw it, which arms it again.
            WidgetRender.refresh(context);
        }
    }
}
