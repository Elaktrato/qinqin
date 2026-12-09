package qinqin.shell;

import static org.junit.Assert.assertEquals;

import android.webkit.WebViewClient;
import org.junit.Test;
import qinqin.shell.LoadFailure.Action;

public class LoadFailureTest {
    private static final int[] REACH_CODES = {
        WebViewClient.ERROR_HOST_LOOKUP,
        WebViewClient.ERROR_CONNECT,
        WebViewClient.ERROR_IO,
        WebViewClient.ERROR_TIMEOUT,
        WebViewClient.ERROR_PROXY_AUTHENTICATION,
    };

    @Test
    public void theFirstPageIsRetriedOnceWhateverTheError() {
        // net::ERR_EMPTY_RESPONSE (the service worker missed the first navigation) arrives as ERROR_UNKNOWN.
        for (int code : new int[] {WebViewClient.ERROR_UNKNOWN, WebViewClient.ERROR_BAD_URL, WebViewClient.ERROR_FILE}) {
            assertEquals(Action.RETRY, LoadFailure.decide(true, true, false, false, code));
            assertEquals(Action.SHOW_ERROR, LoadFailure.decide(true, true, false, true, code));
        }
        for (int code : REACH_CODES) {
            assertEquals(Action.RETRY, LoadFailure.decide(true, true, false, false, code));
            assertEquals(Action.SHOW_ERROR, LoadFailure.decide(true, true, false, true, code));
        }
    }

    @Test
    public void aBadCertificateIsNotRetried() {
        assertEquals(Action.SHOW_ERROR, LoadFailure.decide(true, true, false, false, WebViewClient.ERROR_FAILED_SSL_HANDSHAKE));
    }

    @Test
    public void subframesSubResourcesAndOtherOriginsAreIgnored() {
        for (boolean started : new boolean[] {false, true}) {
            for (boolean retried : new boolean[] {false, true}) {
                assertEquals(Action.IGNORE, LoadFailure.decide(false, true, started, retried, WebViewClient.ERROR_CONNECT));
                assertEquals(Action.IGNORE, LoadFailure.decide(true, false, started, retried, WebViewClient.ERROR_CONNECT));
                assertEquals(Action.IGNORE, LoadFailure.decide(false, false, started, retried, WebViewClient.ERROR_UNKNOWN));
            }
        }
    }

    @Test
    public void afterTheFirstPageOnlyUnreachableServersShowTheErrorScreen() {
        for (int code : REACH_CODES) {
            assertEquals(Action.SHOW_ERROR, LoadFailure.decide(true, true, true, false, code));
        }
        assertEquals(Action.SHOW_ERROR, LoadFailure.decide(true, true, true, false, WebViewClient.ERROR_FAILED_SSL_HANDSHAKE));
        // An aborted navigation and the other codes are the web app's own business; no retry once the page is up.
        assertEquals(Action.IGNORE, LoadFailure.decide(true, true, true, false, WebViewClient.ERROR_UNKNOWN));
        assertEquals(Action.IGNORE, LoadFailure.decide(true, true, true, true, WebViewClient.ERROR_UNSUPPORTED_SCHEME));
    }

    @Test
    public void reasonsMatchTheFirstRunScreensKinds() {
        assertEquals("timeout", LoadFailure.reason(WebViewClient.ERROR_TIMEOUT));
        assertEquals("tls", LoadFailure.reason(WebViewClient.ERROR_FAILED_SSL_HANDSHAKE));
        assertEquals("unreachable", LoadFailure.reason(WebViewClient.ERROR_HOST_LOOKUP));
        assertEquals("unreachable", LoadFailure.reason(WebViewClient.ERROR_CONNECT));
        assertEquals("unreachable", LoadFailure.reason(WebViewClient.ERROR_UNKNOWN));
        assertEquals("unreachable", LoadFailure.reason(-999));
    }
}
