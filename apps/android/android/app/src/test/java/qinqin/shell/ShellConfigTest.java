package qinqin.shell;

import static org.junit.Assert.assertEquals;
import static org.junit.Assert.assertFalse;
import static org.junit.Assert.assertTrue;

import com.getcapacitor.CapConfig;
import org.junit.Test;

/** The Capacitor options MainActivity starts with: bridge logging and remote debugging only in a debuggable build. */
public class ShellConfigTest {
    @Test
    public void aReleaseBuildLogsNoBridgeCalls() {
        CapConfig c = ShellConfig.builder(null, false, 0xffffffff).create();
        assertFalse(c.isLoggingEnabled());
        assertFalse(c.isWebContentsDebuggingEnabled());
        assertFalse(c.isMixedContentAllowed());
    }

    @Test
    public void aDebugBuildKeepsTheLogging() {
        CapConfig c = ShellConfig.builder(null, true, 0xffffffff).create();
        assertTrue(c.isLoggingEnabled());
        assertTrue(c.isWebContentsDebuggingEnabled());
        assertFalse(c.isMixedContentAllowed());
    }

    @Test
    public void theWebViewBackgroundIsTheChromeColour() {
        assertEquals("#201533", ShellConfig.builder(null, false, 0xff201533).create().getBackgroundColor());
        assertEquals("#ffffff", ShellConfig.webColor(0xffffffff));
        assertEquals("#000000", ShellConfig.webColor(0xff000000));
        assertEquals("#0b6bcb", ShellConfig.webColor(0x0b6bcb));
    }
}
