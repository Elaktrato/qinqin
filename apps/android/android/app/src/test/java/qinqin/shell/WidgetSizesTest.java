package qinqin.shell;

import static org.junit.Assert.assertFalse;
import static org.junit.Assert.assertTrue;

import org.junit.Test;

/** Which of the widget's two layouts a size gets (#468): the buttons need a second row. */
public class WidgetSizesTest {
    @Test
    public void aLowWidgetShowsTheNumbersOnly() {
        assertTrue(WidgetSizes.compact(250, 60));
        assertTrue(WidgetSizes.compact(250, WidgetSizes.FULL_MIN_HEIGHT_DP - 1));
        assertTrue(WidgetSizes.compact(WidgetSizes.FULL_MIN_WIDTH_DP - 1, 200));
    }

    @Test
    public void aWidgetOfTwoRowsShowsTheButtonsToo() {
        assertFalse(WidgetSizes.compact(WidgetSizes.FULL_MIN_WIDTH_DP, WidgetSizes.FULL_MIN_HEIGHT_DP));
        assertFalse(WidgetSizes.compact(320, 180));
    }

    @Test
    public void noSizeKnownYetGetsTheFullLayout() {
        assertFalse(WidgetSizes.compact(0, 0));
    }
}
