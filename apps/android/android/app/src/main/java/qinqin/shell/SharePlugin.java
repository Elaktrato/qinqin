package qinqin.shell;

import android.content.Intent;
import com.getcapacitor.JSArray;
import com.getcapacitor.JSObject;
import com.getcapacitor.Plugin;
import com.getcapacitor.PluginCall;
import com.getcapacitor.PluginMethod;
import com.getcapacitor.annotation.CapacitorPlugin;

/** Share out (the system share sheet with a text) and what comes in (IncomingStore). */
@CapacitorPlugin(name = "QinqinShare")
public class SharePlugin extends Plugin {
    private static final int MAX_OUT = 20000;

    /** The window event the web app also listens to (INCOMING_EVENT in apps/web lib/native/incoming.ts). */
    static final String INCOMING_EVENT = "qinqinIncoming";

    /**
     * An arrival is announced twice: the plugin event, and a window event. Capacitor's bridge.reset() runs on
     * onPageStarted, on the UI thread, and can land after a page the service worker served has already added its
     * plugin listener, which it then wipes ("No listeners found for event incoming", #352); a window listener
     * survives it. The web app takes the queue either way, and taking an empty queue is harmless.
     */
    @Override
    public void load() {
        IncomingStore.onArrival(() -> {
            notifyListeners("incoming", new JSObject());
            getBridge().triggerWindowJSEvent(INCOMING_EVENT);
        });
    }

    /** `{text, title?}`: opens the share sheet. Resolves when it is shown; what the person does there is not reported. */
    @PluginMethod
    public void shareText(PluginCall call) {
        String text = call.getString("text", "");
        if (text == null || text.trim().isEmpty()) {
            call.reject("nothing to share");
            return;
        }
        if (text.length() > MAX_OUT) text = text.substring(0, MAX_OUT);
        Intent send = new Intent(Intent.ACTION_SEND);
        send.setType("text/plain");
        send.putExtra(Intent.EXTRA_TEXT, text);
        String title = call.getString("title");
        if (title != null && !title.isEmpty()) send.putExtra(Intent.EXTRA_SUBJECT, title.length() > 200 ? title.substring(0, 200) : title);
        Intent chooser = Intent.createChooser(send, null);
        getActivity().startActivity(chooser);
        call.resolve();
    }

    /** `{items: [{kind: "text" | "route", value}]}`: what arrived since the last call; the queue is emptied. */
    @PluginMethod
    public void takeIncoming(PluginCall call) {
        JSArray items = new JSArray();
        for (IncomingStore.Item i : IncomingStore.drain()) {
            JSObject o = new JSObject();
            o.put("kind", i.kind);
            o.put("value", i.value);
            items.put(o);
        }
        JSObject r = new JSObject();
        r.put("items", items);
        call.resolve(r);
    }

    @Override
    protected void handleOnDestroy() {
        IncomingStore.onArrival(null);
    }
}
