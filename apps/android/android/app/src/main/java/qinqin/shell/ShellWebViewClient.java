package qinqin.shell;

import android.graphics.Bitmap;
import android.net.Uri;
import android.net.http.SslError;
import android.os.Handler;
import android.os.Looper;
import android.util.Log;
import android.view.View;
import android.webkit.SslErrorHandler;
import android.webkit.WebResourceError;
import android.webkit.WebResourceResponse;
import android.webkit.WebResourceRequest;
import android.webkit.WebView;
import com.getcapacitor.Bridge;
import com.getcapacitor.BridgeWebViewClient;

/**
 * The stock Capacitor client, plus: when the saved server's own page fails to load (nothing answered, no service
 * worker could serve it, or its certificate is bad), the activity restarts into the first-run screen, which shows
 * the error with Retry and Change server. Chrome's error page is never shown for the app's own origin.
 *
 * The first page of a launch gets one retry after a second, whatever the error (LoadFailure): on an offline cold
 * start the service worker sometimes misses the first navigation and Chromium answers it from the network with
 * net::ERR_EMPTY_RESPONSE, while the second try is served by the worker. The WebView is hidden until then, so
 * Chrome's error page does not flash. If the retry fails too, the first-run screen shows the error. Each retry logs
 * one line, tag qinqin-shell, "offline retry" with the error code and Chromium's name for it (no address): the
 * emulator driver counts them (shellRetries) and judges a cold start on the page the retry brings (e2e/firstPage.mjs).
 */
class ShellWebViewClient extends BridgeWebViewClient {
    static final String LOG_TAG = "qinqin-shell";

    private final MainActivity activity;
    private final String server;
    private final Handler handler = new Handler(Looper.getMainLooper());
    /** A page of this launch has loaded without an error. */
    private boolean started = false;
    /** The first page was retried once in this launch. */
    private boolean retried = false;
    /** The main frame's current load failed: its onPageFinished is Chrome's error page, not a start. */
    private boolean mainFrameFailed = false;

    ShellWebViewClient(Bridge bridge, MainActivity activity, String server) {
        super(bridge);
        this.activity = activity;
        this.server = server;
    }

    private boolean isServerPage(Uri url) {
        return server != null && url != null && server.equals(url.getScheme() + "://" + url.getAuthority());
    }

    @Override
    public void onReceivedError(WebView view, WebResourceRequest request, WebResourceError error) {
        super.onReceivedError(view, request, error);
        boolean mainFrame = request.isForMainFrame();
        boolean serverPage = isServerPage(request.getUrl());
        if (mainFrame && serverPage) mainFrameFailed = true;
        int code = error.getErrorCode();
        switch (LoadFailure.decide(mainFrame, serverPage, started, retried, code)) {
            case RETRY:
                retried = true;
                view.setVisibility(View.INVISIBLE);
                String url = request.getUrl().toString();
                // Chromium's name of the failure ("net::ERR_SOCKET_NOT_CONNECTED"): it tells a load the service worker
                // never saw from one it failed. No address.
                CharSequence description = error.getDescription();
                handler.postDelayed(() -> {
                    if (started || activity.isFinishing() || activity.isDestroyed()) return;
                    Log.i(LOG_TAG, "offline retry (error " + code + ", " + description + ")");
                    view.loadUrl(url);
                }, LoadFailure.RETRY_DELAY_MS);
                break;
            case SHOW_ERROR:
                activity.showFirstRunError(LoadFailure.reason(code));
                break;
            default:
                // A subframe or sub-resource, another origin, or (after the first page) ERROR_UNKNOWN, an aborted
                // navigation and the rest: leave the page alone.
                break;
        }
    }

    /**
     * The server answered the first page with an HTTP error (a proxy's 502, a 404 from something that is not
     * qinqin): there is nothing to use, so offer the first-run screen. Only the initial load counts; later
     * navigations are the web app's own. A service-worker answer (offline start) is a 200 and never lands here.
     */
    @Override
    public void onReceivedHttpError(WebView view, WebResourceRequest request, WebResourceResponse response) {
        super.onReceivedHttpError(view, request, response);
        if (!started && request.isForMainFrame() && isServerPage(request.getUrl()) && response.getStatusCode() >= 400) {
            activity.showFirstRunError("notQinqin");
        }
    }

    @Override
    public void onPageStarted(WebView view, String url, Bitmap favicon) {
        super.onPageStarted(view, url, favicon);
        mainFrameFailed = false;
    }

    /** A load that ended on Chrome's error page (mainFrameFailed) is not a start: the retry or the error screen follows. */
    @Override
    public void onPageFinished(WebView view, String url) {
        super.onPageFinished(view, url);
        if (mainFrameFailed) return;
        started = true;
        view.setVisibility(View.VISIBLE);
    }

    @Override
    public void onReceivedSslError(WebView view, SslErrorHandler handler, SslError error) {
        handler.cancel();
        if (isServerPage(Uri.parse(error.getUrl()))) activity.showFirstRunError("tls");
    }
}
