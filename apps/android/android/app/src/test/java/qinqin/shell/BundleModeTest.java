package qinqin.shell;

import static org.junit.Assert.assertEquals;
import static org.junit.Assert.assertFalse;
import static org.junit.Assert.assertNull;
import static org.junit.Assert.assertTrue;

import org.junit.Test;

/** #456: which web app the shell runs for the saved server, and when it may switch (docs/contracts/app-origin/). */
public class BundleModeTest {
    private static final String LAN = "http://192.168.1.20:8085";

    @Test
    public void onlyPlainHttpPrivateNonLoopbackServersAreEligible() {
        assertTrue(BundleMode.eligible(LAN));
        assertTrue(BundleMode.eligible("http://10.0.2.2:8085"));
        assertTrue(BundleMode.eligible("http://nas.local"));
        assertFalse(BundleMode.eligible("https://qinqin.example.org"));
        assertFalse(BundleMode.eligible("https://192.168.1.20"));
        assertFalse(BundleMode.eligible("http://localhost:8085"));
        assertFalse(BundleMode.eligible("http://app.localhost"));
        assertFalse(BundleMode.eligible("http://127.0.0.1:8085"));
        assertFalse(BundleMode.eligible("http://[::1]:8085"));
        assertFalse(BundleMode.eligible("http://example.org"));
        assertFalse(BundleMode.eligible(null));
        assertFalse(BundleMode.eligible("http://192.168.1.20/path"));
    }

    @Test
    public void wantedFollowsTheCheck() {
        assertEquals(BundleMode.Mode.BUNDLED, BundleMode.wanted(LAN, BundleMode.Compat.UNKNOWN));
        assertEquals(BundleMode.Mode.BUNDLED, BundleMode.wanted(LAN, BundleMode.Compat.OK));
        assertEquals(BundleMode.Mode.SERVER, BundleMode.wanted(LAN, BundleMode.Compat.NO_CORS));
        assertEquals(BundleMode.Mode.SERVER, BundleMode.wanted(LAN, BundleMode.Compat.TOO_OLD));
        assertEquals(BundleMode.Mode.SERVER, BundleMode.wanted("https://qinqin.example.org", BundleMode.Compat.OK));
    }

    @Test
    public void aFreshSaveStartsInTheWantedMode() {
        assertEquals(BundleMode.Mode.BUNDLED, BundleMode.decide(LAN, BundleMode.Compat.UNKNOWN, null, null));
        assertEquals(BundleMode.Mode.SERVER, BundleMode.decide(LAN, BundleMode.Compat.TOO_OLD, null, null));
    }

    @Test
    public void intoTheBundleOnlyOnceTheServerSaidYesAndTheOutboxIsEmpty() {
        BundleMode.Mode server = BundleMode.Mode.SERVER;
        assertEquals(BundleMode.Mode.BUNDLED, BundleMode.decide(LAN, BundleMode.Compat.OK, server, 0));
        assertEquals(server, BundleMode.decide(LAN, BundleMode.Compat.OK, server, null));
        assertEquals(server, BundleMode.decide(LAN, BundleMode.Compat.OK, server, 3));
        // Not checked yet (an upgrade from before #456): stay until a check says OK.
        assertEquals(server, BundleMode.decide(LAN, BundleMode.Compat.UNKNOWN, server, 0));
    }

    @Test
    public void outOfTheBundleAtOnceWhenTheServerRefusesIt() {
        BundleMode.Mode bundled = BundleMode.Mode.BUNDLED;
        // The bundled page cannot reach such a server, so its outbox could never drain.
        assertEquals(BundleMode.Mode.SERVER, BundleMode.decide(LAN, BundleMode.Compat.TOO_OLD, bundled, 2));
        assertEquals(BundleMode.Mode.SERVER, BundleMode.decide(LAN, BundleMode.Compat.NO_CORS, bundled, null));
        assertEquals(bundled, BundleMode.decide(LAN, BundleMode.Compat.OK, bundled, 5));
        assertEquals(bundled, BundleMode.decide(LAN, BundleMode.Compat.UNKNOWN, bundled, null));
    }

    @Test
    public void compatNeedsCorsAndAContractNoOlderThanTheBundle() {
        assertEquals(BundleMode.Compat.NO_CORS, BundleMode.compat(182, 182, false));
        assertEquals(BundleMode.Compat.TOO_OLD, BundleMode.compat(181, 182, true));
        assertEquals(BundleMode.Compat.TOO_OLD, BundleMode.compat(null, 182, true));
        assertEquals(BundleMode.Compat.OK, BundleMode.compat(182, 182, true));
        assertEquals(BundleMode.Compat.OK, BundleMode.compat(190, 182, true));
    }

    @Test
    public void eachServerGetsANameOfItsOwnUnderLocalhost() {
        // docs/contracts/app-origin/README.md: "s" and the first 8 bytes of the SHA-256 of the origin, in hex.
        assertEquals("s2f44a8eb9e5d9a57.localhost", BundleMode.hostFor(LAN));
        assertEquals("see3f430c54174ea0.localhost", BundleMode.hostFor("http://nas.local"));
        assertEquals("http://s2f44a8eb9e5d9a57.localhost", BundleMode.appOrigin(LAN));
    }

    @Test
    public void storedModes() {
        assertNull(ServerStore.modeOf("new"));
        assertEquals(BundleMode.Mode.BUNDLED, ServerStore.modeOf("bundled"));
        assertEquals(BundleMode.Mode.SERVER, ServerStore.modeOf("server"));
        // A server saved before #456 has no stored mode: it ran the server's web app.
        assertEquals(BundleMode.Mode.SERVER, ServerStore.modeOf(null));
    }

    @Test
    public void contractsAreReadFromTheBundleAndTheVersionAnswer() {
        assertEquals(Integer.valueOf(182), BundleInfo.parse("{\"contract\":182}"));
        assertEquals(Integer.valueOf(182), BundleInfo.parse("{ \"contract\" : 182 }\n"));
        assertNull(BundleInfo.parse("{}"));
        assertNull(BundleInfo.parse(null));
        assertEquals(Integer.valueOf(190), ServerCheck.contract("{\"app\":\"qinqin\",\"version\":\"0.14.0\",\"contract\":190}"));
        assertNull(ServerCheck.contract("{\"app\":\"qinqin\",\"version\":\"0.7.0\"}"));
        assertNull(ServerCheck.contract(null));
    }
}
