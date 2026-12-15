package qinqin.shell;

/**
 * The widget's two layouts (#468): the full one (the numbers, then Look up and Add a word) needs about two cells of
 * height; a lower or narrower widget shows the numbers only (a tap still opens Study). Pure (WidgetSizesTest).
 */
final class WidgetSizes {
    static final int FULL_MIN_WIDTH_DP = 180;
    static final int FULL_MIN_HEIGHT_DP = 110;

    private WidgetSizes() {}

    /** Whether a widget of this size (dp; 0 when the launcher has not said) gets the numbers-only layout. */
    static boolean compact(int widthDp, int heightDp) {
        if (widthDp <= 0 || heightDp <= 0) return false;
        return widthDp < FULL_MIN_WIDTH_DP || heightDp < FULL_MIN_HEIGHT_DP;
    }
}
