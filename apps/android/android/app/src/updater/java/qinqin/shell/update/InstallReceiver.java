package qinqin.shell.update;

import android.content.BroadcastReceiver;
import android.content.Context;
import android.content.Intent;
import android.content.pm.PackageInstaller;
import android.os.Build;

/**
 * The answer of the PackageInstaller session (#731). Not exported: only the session's own PendingIntent, which the
 * system fills, reaches it. "Pending user action" shows Android's install prompt (the intent the system put in the
 * answer); a success replaces the app (Android restarts nothing: the person opens it again); any failure, a cancelled
 * prompt included, goes back to the updater, which says so.
 */
public class InstallReceiver extends BroadcastReceiver {
    @Override
    @SuppressWarnings("deprecation")
    public void onReceive(Context context, Intent intent) {
        int status = intent.getIntExtra(PackageInstaller.EXTRA_STATUS, PackageInstaller.STATUS_FAILURE);
        Updater updater = Updater.get(context);
        if (status == PackageInstaller.STATUS_PENDING_USER_ACTION) {
            Intent confirm = Build.VERSION.SDK_INT >= Build.VERSION_CODES.TIRAMISU
                ? intent.getParcelableExtra(Intent.EXTRA_INTENT, Intent.class)
                : intent.getParcelableExtra(Intent.EXTRA_INTENT);
            if (confirm == null) {
                updater.installFinished("install");
                return;
            }
            confirm.addFlags(Intent.FLAG_ACTIVITY_NEW_TASK);
            try {
                context.startActivity(confirm);
                updater.promptShown();
            } catch (RuntimeException e) {
                updater.installFinished("install");
            }
            return;
        }
        if (status == PackageInstaller.STATUS_SUCCESS) {
            updater.installFinished(null);
        } else if (status == PackageInstaller.STATUS_FAILURE_ABORTED) {
            updater.installFinished("cancelled");
        } else {
            updater.installFinished("install");
        }
    }
}
