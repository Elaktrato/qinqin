package qinqin.shell;

import android.app.Activity;
import android.content.Intent;
import android.os.Bundle;

/**
 * The target of the launcher shortcut "Change server" (res/xml/shortcuts.xml). Not exported: the launcher starts a
 * shortcut as this app, so it reaches this activity, and no other app can (#424 review). It hands the request to
 * MainActivity in memory (ServerChange), opens it with a plain MAIN intent and finishes, like NotificationTapActivity.
 */
public class ChangeServerActivity extends Activity {
    @Override
    protected void onCreate(Bundle savedInstanceState) {
        super.onCreate(savedInstanceState);
        ServerChange.request();
        startActivity(new Intent(this, MainActivity.class)
            .setAction(Intent.ACTION_MAIN)
            .addFlags(Intent.FLAG_ACTIVITY_NEW_TASK | Intent.FLAG_ACTIVITY_SINGLE_TOP));
        finish();
    }
}
