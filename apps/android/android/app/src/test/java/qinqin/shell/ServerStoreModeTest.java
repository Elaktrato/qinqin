package qinqin.shell;

import static org.junit.Assert.assertEquals;
import static org.junit.Assert.assertNull;

import android.content.Context;
import org.junit.Test;

/** #456: the bundled web app's state is kept per server and survives saving another one. */
public class ServerStoreModeTest {
    private static final String A = "http://192.168.1.20:8085";
    private static final String B = "http://192.168.1.30:8085";
    private final FakePrefs prefs = new FakePrefs();
    private final Context c = FakePrefs.context(prefs);

    @Test
    public void aFirstSaveIsNewAndItsFirstModeStartsWithAnEmptyOutbox() {
        ServerStore.set(c, A);
        assertNull(ServerStore.lastMode(c, A));
        ServerStore.ranIn(c, A, BundleMode.Mode.BUNDLED);
        assertEquals(BundleMode.Mode.BUNDLED, ServerStore.lastMode(c, A));
        assertEquals(Integer.valueOf(0), ServerStore.outbox(c, A, BundleMode.Mode.BUNDLED));
        // A check that refuses the app switches at once: nothing ran in the bundled origin yet.
        assertEquals(BundleMode.Mode.SERVER, BundleMode.decide(A, BundleMode.Compat.NO_CORS, BundleMode.Mode.BUNDLED, 0));
    }

    @Test
    public void aServerSavedBeforeTheBundleRanInServerMode() {
        prefs.values.put("server_url", A);
        assertEquals(BundleMode.Mode.SERVER, ServerStore.lastMode(c, A));
        ServerStore.ranIn(c, A, BundleMode.Mode.BUNDLED);
        assertNull("no report from the new mode yet", ServerStore.outbox(c, A, BundleMode.Mode.BUNDLED));
    }

    @Test
    public void onAnInstallFromBeforeTheBundleNoServerIsNew() {
        // Used server A before #456, then "Change server": only the last address is left.
        prefs.values.put("last_url", A);
        ServerStore.noteInstall(c);
        ServerStore.set(c, A);
        assertEquals("A's own origin may hold data", BundleMode.Mode.SERVER, ServerStore.lastMode(c, A));
        ServerStore.ranIn(c, A, BundleMode.Mode.SERVER);
        assertNull("waits for A's report", ServerStore.outbox(c, A, BundleMode.Mode.SERVER));
        ServerStore.set(c, B);
        assertEquals(BundleMode.Mode.SERVER, ServerStore.lastMode(c, B));
    }

    @Test
    public void theFirstStartOfAFreshInstallKeepsItFresh() {
        ServerStore.noteInstall(c);
        ServerStore.set(c, A);
        ServerStore.noteInstall(c);
        ServerStore.set(c, B);
        assertNull(ServerStore.lastMode(c, B));
    }

    @Test
    public void savingTheSameOrAnotherServerKeepsEachServersState() {
        ServerStore.set(c, A);
        ServerStore.ranIn(c, A, BundleMode.Mode.SERVER);
        ServerStore.reportOutbox(c, A, BundleMode.Mode.SERVER, 3, 0);
        ServerStore.checked(c, A, BundleMode.Compat.TOO_OLD, 180);

        ServerStore.clear(c);
        ServerStore.set(c, A);
        assertEquals(BundleMode.Mode.SERVER, ServerStore.lastMode(c, A));
        assertEquals(Integer.valueOf(3), ServerStore.outbox(c, A, BundleMode.Mode.SERVER));

        ServerStore.set(c, B);
        assertNull(ServerStore.lastMode(c, B));
        assertEquals(BundleMode.Compat.UNKNOWN, ServerStore.compat(c, B));
        ServerStore.set(c, A);
        assertEquals(BundleMode.Mode.SERVER, ServerStore.lastMode(c, A));
        assertEquals(Integer.valueOf(3), ServerStore.outbox(c, A, BundleMode.Mode.SERVER));
        assertEquals(BundleMode.Compat.TOO_OLD, ServerStore.compat(c, A));
        assertEquals(Integer.valueOf(180), ServerStore.contract(c, A));
    }

    @Test
    public void aChangeOfModeWaitsForTheNewModesOwnReport() {
        ServerStore.set(c, A);
        ServerStore.ranIn(c, A, BundleMode.Mode.SERVER);
        ServerStore.reportOutbox(c, A, BundleMode.Mode.BUNDLED, 0, 0);
        ServerStore.ranIn(c, A, BundleMode.Mode.BUNDLED);
        assertNull(ServerStore.outbox(c, A, BundleMode.Mode.BUNDLED));
    }

    @Test
    public void aVerdictIsWeighedAgainAgainstTheBundleOfThisApp() {
        ServerStore.set(c, A);
        assertEquals(BundleMode.Compat.UNKNOWN, ServerStore.compat(c, A, 185));
        ServerStore.checked(c, A, BundleMode.Compat.OK, 185);
        assertEquals(BundleMode.Compat.OK, ServerStore.compat(c, A, 185));
        // An app update whose web app needs contract 190: the same server is too old now.
        assertEquals(BundleMode.Compat.TOO_OLD, ServerStore.compat(c, A, 190));
        ServerStore.checked(c, A, BundleMode.Compat.NO_CORS, 190);
        assertEquals(BundleMode.Compat.NO_CORS, ServerStore.compat(c, A, 100));
    }

    @Test
    public void anAnswerWithoutAContractForgetsTheOldOne() {
        ServerStore.set(c, A);
        ServerStore.checked(c, A, BundleMode.Compat.OK, 185);
        ServerStore.checked(c, A, BundleMode.Compat.TOO_OLD, null);
        assertNull(ServerStore.contract(c, A));
        assertEquals(BundleMode.Compat.TOO_OLD, ServerStore.compat(c, A, 185));
    }

    @Test
    public void filesKeptOnlyOnThePhoneHoldTheModeLikeTheOutbox() {
        prefs.values.put("server_url", A);
        ServerStore.ranIn(c, A, BundleMode.Mode.SERVER);
        assertNull(ServerStore.outbox(c, A, BundleMode.Mode.SERVER));
        ServerStore.reportOutbox(c, A, BundleMode.Mode.SERVER, 0, null);
        assertNull("files not reported yet", ServerStore.outbox(c, A, BundleMode.Mode.SERVER));
        ServerStore.reportOutbox(c, A, BundleMode.Mode.SERVER, null, 2);
        assertEquals(Integer.valueOf(2), ServerStore.outbox(c, A, BundleMode.Mode.SERVER));
        ServerStore.reportOutbox(c, A, BundleMode.Mode.SERVER, null, 0);
        assertEquals(Integer.valueOf(0), ServerStore.outbox(c, A, BundleMode.Mode.SERVER));
    }
}
