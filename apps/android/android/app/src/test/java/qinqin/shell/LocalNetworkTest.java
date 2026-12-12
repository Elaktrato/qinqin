package qinqin.shell;

import static org.junit.Assert.assertEquals;
import static org.junit.Assert.assertFalse;
import static org.junit.Assert.assertTrue;

import org.junit.Test;

/** Android 17's local network permission (#459): when the shell holds a saved server back, and what it reports. */
public class LocalNetworkTest {
    @Test
    public void onlyAndroid17EnforcesIt() {
        assertFalse(LocalNetwork.enforced(26));
        assertFalse(LocalNetwork.enforced(34));
        assertFalse(LocalNetwork.enforced(36));
        assertTrue(LocalNetwork.enforced(37));
        assertTrue(LocalNetwork.enforced(38));
    }

    @Test
    public void aSavedHomeServerWaitsForThePermissionOnAndroid17() {
        assertTrue(LocalNetwork.mustAsk(37, false, "http://192.168.1.20:8085"));
        assertTrue(LocalNetwork.mustAsk(37, false, "https://nas.local"));
        assertTrue(LocalNetwork.mustAsk(37, false, "http://nas"));
        assertTrue(LocalNetwork.mustAsk(37, false, "http://[fd12::1]:8085"));
        assertTrue(LocalNetwork.mustAsk(37, false, "https://10.0.0.5"));
    }

    @Test
    public void nothingWaitsWithThePermissionBelowAndroid17OrForAPublicServer() {
        assertFalse(LocalNetwork.mustAsk(37, true, "http://192.168.1.20:8085"));
        assertFalse(LocalNetwork.mustAsk(34, false, "http://192.168.1.20:8085"));
        assertFalse(LocalNetwork.mustAsk(36, false, "http://10.0.2.2:8085"));
        assertFalse(LocalNetwork.mustAsk(37, false, "https://qinqin.example.org"));
        assertFalse(LocalNetwork.mustAsk(37, false, "https://100.64.0.1"));
        assertFalse(LocalNetwork.mustAsk(37, false, null));
        assertFalse(LocalNetwork.mustAsk(37, false, "not a url"));
    }

    @Test
    public void theStateTheFirstRunScreenReads() {
        // Below Android 17 the permission does not exist: always granted, never asked.
        assertEquals("granted", LocalNetwork.state(34, false, false, false));
        assertEquals("granted", LocalNetwork.state(36, false, true, false));
        assertEquals("granted", LocalNetwork.state(37, true, true, false));
        assertEquals("prompt", LocalNetwork.state(37, false, false, false));
        // Refused once: Android shows its dialog again while it says a rationale should be shown.
        assertEquals("prompt", LocalNetwork.state(37, false, true, true));
        // Refused for good (or revoked in the settings): only the settings can allow it.
        assertEquals("denied", LocalNetwork.state(37, false, true, false));
    }
}
