package qinqin.shell;

/**
 * The home-screen widget's taps and the launcher's app shortcuts (#468, res/xml/shortcuts.xml): each is an intent
 * action on MainActivity that opens one fixed screen. MainActivity is exported, so it never takes a route from an
 * intent (IncomingStore): any app may start it with any extra. An action names a screen, not a path, so another app
 * can open qinqin's Study or Search with it and nothing else (as it could by launching qinqin).
 */
final class ShellActions {
    static final String STUDY = "qinqin.shell.STUDY";
    static final String LOOK_UP = "qinqin.shell.LOOK_UP";
    static final String ADD_WORD = "qinqin.shell.ADD_WORD";

    private ShellActions() {}

    /**
     * The in-app route of an action, or null. Study opens the study sheet (the Study place opens it, as a reminder's
     * tap does); Look up and Add a word open Search with the keyboard up (apps/web lib/search/start).
     */
    static String routeOf(String action) {
        if (STUDY.equals(action)) return "/study";
        if (LOOK_UP.equals(action)) return "/search?start=lookup";
        if (ADD_WORD.equals(action)) return "/search?start=add";
        return null;
    }
}
