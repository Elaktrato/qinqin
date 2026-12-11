package qinqin.shell;

import android.webkit.WebViewClient;

/**
 * What the shell does when a page load fails (ShellWebViewClient.onReceivedError). Pure, so it is unit-tested.
 *
 * Before the saved server's first page has loaded, any failure of that page is retried once and then shows the
 * first-run screen, whatever its error code: on an offline cold start the service worker sometimes does not start in
 * time for the first navigation, Chromium falls back to the network and gets net::ERR_EMPTY_RESPONSE (reported as
 * ERROR_UNKNOWN), and a second try a second later is served by the worker. Once the page has loaded, only the codes
 * that mean the server cannot be reached show the first-run screen; the rest (an aborted navigation among them) are
 * the web app's own business.
 */
final class LoadFailure {
    enum Action { IGNORE, RETRY, SHOW_ERROR }

    /** The pause before the one retry of the first page. */
    static final long RETRY_DELAY_MS = 1000;

    private LoadFailure() {}

    /**
     * @param mainFrame the failed request was the main frame's document
     * @param serverPage it was on the saved server's origin
     * @param started a page of this launch has loaded (onPageFinished without an error)
     * @param retried the first page was already retried once in this launch
     */
    static Action decide(boolean mainFrame, boolean serverPage, boolean started, boolean retried, int code) {
        if (!mainFrame || !serverPage) return Action.IGNORE;
        if (!started) {
            // A bad certificate stays bad: no point in asking again.
            if (code == WebViewClient.ERROR_FAILED_SSL_HANDSHAKE || retried) return Action.SHOW_ERROR;
            return Action.RETRY;
        }
        switch (code) {
            case WebViewClient.ERROR_HOST_LOOKUP:
            case WebViewClient.ERROR_CONNECT:
            case WebViewClient.ERROR_IO:
            case WebViewClient.ERROR_TIMEOUT:
            case WebViewClient.ERROR_PROXY_AUTHENTICATION:
            case WebViewClient.ERROR_FAILED_SSL_HANDSHAKE:
                return Action.SHOW_ERROR;
            default:
                return Action.IGNORE;
        }
    }

    /** The first-run screen's error kind for a failed load: "timeout", "tls", or "unreachable" for the rest. */
    static String reason(int code) {
        if (code == WebViewClient.ERROR_TIMEOUT) return "timeout";
        if (code == WebViewClient.ERROR_FAILED_SSL_HANDSHAKE) return "tls";
        return "unreachable";
    }
}
