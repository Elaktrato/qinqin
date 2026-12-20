package qinqin.shell.update;

import static org.junit.Assert.assertEquals;
import static org.junit.Assert.assertFalse;
import static org.junit.Assert.assertNotNull;
import static org.junit.Assert.assertNull;
import static org.junit.Assert.assertTrue;

import java.util.List;
import java.util.Map;
import org.junit.Test;

/**
 * #731: the app compares versions as the server's release check does (server/internal/update/semver.go). The cases are
 * the Go tests' (semver_test.go), and the relation cases are read from the server's own fixture,
 * docs/contracts/version/update-check.json, so both sides answer the same.
 */
public class SemVerTest {
    @Test
    public void parsesWhatTheServerParses() {
        for (String ok : new String[] {"1.2.3", "v1.2.3", "0.7.0-rc1", "1.0.0-alpha.1", "1.0.0+build.5", "v10.20.30-rc.2+x"}) {
            assertNotNull(ok, SemVer.parse(ok));
        }
        for (String bad : new String[] {"", "dev", "1.2", "1.2.3.4", "01.2.3", "1.2.3-", "1.2.3-01", "a.b.c", "1.2.x", "1.0.0-a..b", null}) {
            assertNull(String.valueOf(bad), SemVer.parse(bad));
        }
    }

    @Test
    public void ordersBySemverPrecedence() {
        String[] chain = {"1.0.0-alpha", "1.0.0-alpha.1", "1.0.0-alpha.beta", "1.0.0-beta", "1.0.0-beta.2", "1.0.0-beta.11", "1.0.0-rc.1", "1.0.0", "1.0.1", "1.1.0", "2.0.0", "10.0.0"};
        for (int i = 0; i < chain.length; i++) {
            for (int j = 0; j < chain.length; j++) {
                int want = Integer.signum(Integer.compare(i, j));
                assertEquals(chain[i] + " vs " + chain[j], want, Integer.signum(SemVer.parse(chain[i]).compareTo(SemVer.parse(chain[j]))));
            }
        }
        assertEquals(0, SemVer.parse("v1.2.3+one").compareTo(SemVer.parse("1.2.3+two")));
        assertEquals("1.2.3", SemVer.parse("v1.2.3+one").toString());
        SemVer pre = SemVer.parse("v0.7.0-rc1");
        assertTrue(pre.prerelease());
        assertEquals("0.7.0-rc1", pre.toString());
        assertFalse(SemVer.parse("0.7.0").prerelease());
        // Numbers past an int still compare as numbers.
        assertTrue(SemVer.parse("1.0.0-99999999999").compareTo(SemVer.parse("1.0.0-100000000000")) < 0);
    }

    @Test
    @SuppressWarnings("unchecked")
    public void relationMatchesTheServersFixture() throws Exception {
        Map<String, Object> fixture = (Map<String, Object>) Json.parse(Fixtures.repoFile("docs/contracts/version/update-check.json"));
        List<Object> cases = (List<Object>) fixture.get("relation");
        assertTrue(cases.size() >= 8);
        for (Object c : cases) {
            Map<String, Object> m = (Map<String, Object>) c;
            String installed = (String) m.get("installed");
            String latest = (String) m.get("latest");
            assertEquals(installed + " vs " + latest, m.get("update"), SemVer.relation(installed, latest));
        }
    }
}
