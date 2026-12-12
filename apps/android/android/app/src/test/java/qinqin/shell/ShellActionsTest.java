package qinqin.shell;

import static org.junit.Assert.assertEquals;
import static org.junit.Assert.assertNull;

import org.junit.Test;

/** The widget's taps and the launcher shortcuts (#468): fixed actions, each to one fixed in-app route. */
public class ShellActionsTest {
    @Test
    public void eachActionOpensItsScreen() {
        assertEquals("/study", ShellActions.routeOf(ShellActions.STUDY));
        assertEquals("/search?start=lookup", ShellActions.routeOf(ShellActions.LOOK_UP));
        assertEquals("/search?start=add", ShellActions.routeOf(ShellActions.ADD_WORD));
    }

    @Test
    public void anyOtherActionOpensNothing() {
        assertNull(ShellActions.routeOf(null));
        assertNull(ShellActions.routeOf("android.intent.action.MAIN"));
        assertNull(ShellActions.routeOf("qinqin.shell.CHANGE_SERVER"));
        assertNull(ShellActions.routeOf("qinqin.shell.study"));
    }

    @Test
    public void everyRoutePassesTheIncomingRouteRule() {
        for (String a : new String[] {ShellActions.STUDY, ShellActions.LOOK_UP, ShellActions.ADD_WORD}) {
            String route = ShellActions.routeOf(a);
            assertEquals(route, IncomingText.route(route));
        }
    }
}
