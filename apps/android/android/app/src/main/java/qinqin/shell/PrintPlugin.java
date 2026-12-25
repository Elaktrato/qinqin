package qinqin.shell;

import android.content.Context;
import android.print.PrintAttributes;
import android.print.PrintDocumentAdapter;
import android.print.PrintManager;
import android.webkit.WebView;
import com.getcapacitor.Plugin;
import com.getcapacitor.PluginCall;
import com.getcapacitor.PluginMethod;
import com.getcapacitor.annotation.CapacitorPlugin;

/**
 * Printing (apps/web lib/native/print.ts): the WebView ignores window.print(), so the web app asks here instead. The
 * page goes to Android's print service as the WebView renders it for print (its print styles); the system dialog
 * offers the printers and "Save as PDF".
 */
@CapacitorPlugin(name = "QinqinPrint")
public class PrintPlugin extends Plugin {
    private static final int MAX_TITLE = 200;

    /** `{title}`: opens the print dialog. Resolves when it is shown; what the person does there is not reported. */
    @PluginMethod
    public void print(PluginCall call) {
        String title = call.getString("title", "");
        if (title == null || title.trim().isEmpty()) title = "qinqin";
        if (title.length() > MAX_TITLE) title = title.substring(0, MAX_TITLE);
        final String job = title;
        getActivity().runOnUiThread(() -> {
            try {
                PrintManager manager = (PrintManager) getActivity().getSystemService(Context.PRINT_SERVICE);
                WebView view = getBridge().getWebView();
                if (manager == null || view == null) {
                    call.reject("printing is not available");
                    return;
                }
                PrintDocumentAdapter adapter = view.createPrintDocumentAdapter(job);
                PrintAttributes attributes = new PrintAttributes.Builder()
                    .setMediaSize(PrintAttributes.MediaSize.ISO_A4)
                    .build();
                manager.print(job, adapter, attributes);
                call.resolve();
            } catch (RuntimeException e) {
                call.reject("printing is not available");
            }
        });
    }
}
