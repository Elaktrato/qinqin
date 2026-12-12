package qinqin.shell;

import android.appwidget.AppWidgetManager;
import android.appwidget.AppWidgetProvider;
import android.content.Context;
import android.content.Intent;
import android.os.Bundle;

/**
 * The home-screen widget (#468, res/xml/widget_study.xml): the cards due now, the new cards left today and the streak
 * of the current workspace, when they were counted, and Look up and Add a word. It draws what the web app handed over
 * (WidgetStore, through ShellPlugin.setWidget) and never asks the server. WidgetRender draws it and arms the alarm
 * that turns it into "Open to update" when the learner's next day starts.
 *
 * Exported, as every widget provider is (the system's widget service sends it APPWIDGET_UPDATE). The other broadcasts
 * it takes only redraw it from the store: the alarm (ACTION_REFRESH) and a change of the clock or the time zone.
 */
public class StudyWidget extends AppWidgetProvider {
    static final String ACTION_REFRESH = "qinqin.shell.WIDGET_REFRESH";

    @Override
    public void onReceive(Context context, Intent intent) {
        String a = intent.getAction();
        if (ACTION_REFRESH.equals(a) || Intent.ACTION_TIME_CHANGED.equals(a) || Intent.ACTION_TIMEZONE_CHANGED.equals(a)) {
            WidgetRender.refresh(context);
            return;
        }
        super.onReceive(context, intent);
    }

    @Override
    public void onUpdate(Context context, AppWidgetManager manager, int[] ids) {
        WidgetRender.refresh(context);
    }

    @Override
    public void onAppWidgetOptionsChanged(Context context, AppWidgetManager manager, int id, Bundle options) {
        WidgetRender.refresh(context);
    }

    @Override
    public void onDisabled(Context context) {
        WidgetRender.disarm(context);
    }
}
