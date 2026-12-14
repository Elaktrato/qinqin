package qinqin.shell;

import static org.junit.Assert.assertFalse;
import static org.junit.Assert.assertTrue;

import org.junit.Test;

/** "Change server" reaches MainActivity only through ChangeServerActivity's flag, once per use (#424 review). */
public class ServerChangeTest {
    @Test
    public void aRequestIsTakenOnce() {
        ServerChange.consume();
        assertFalse(ServerChange.consume());
        ServerChange.request();
        assertTrue(ServerChange.consume());
        assertFalse(ServerChange.consume());
    }
}
