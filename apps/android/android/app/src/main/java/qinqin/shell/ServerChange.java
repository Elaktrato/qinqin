package qinqin.shell;

import java.util.concurrent.atomic.AtomicBoolean;

/**
 * The launcher shortcut "Change server", handed to MainActivity in memory (#424 review). MainActivity is exported, so
 * an intent action alone would let any app on the phone make the shell forget its saved server. The shortcut targets
 * ChangeServerActivity, which is not exported, and only that sets this flag; MainActivity forgets the server only when
 * it can take the flag.
 */
final class ServerChange {
    private static final AtomicBoolean requested = new AtomicBoolean(false);

    private ServerChange() {}

    /** The shortcut was used. */
    static void request() {
        requested.set(true);
    }

    /** Whether the shortcut was used since the last call; true at most once per use. */
    static boolean consume() {
        return requested.getAndSet(false);
    }
}
