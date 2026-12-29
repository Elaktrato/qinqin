// The component library (#98; the v0.11.0 parts of design §9, #355). APIs: the header comment of each file and
// docs/contracts/themes/README.md "Design rules and base components". Every export has a gallery entry
// (testing/Gallery.svelte, gallery.gallery.test.ts) in qinqin Day and Night.
//
// What looks tappable (design review 2026-12-29), so a new screen tells labels from actions at a glance:
//   - soft filled pill (Tag)            information: a level, a status, a kind; never a button
//   - filled accent (Button primary)    the one main action of a screen or a step
//   - outline (Button secondary)        any other button
//   - bold accent text (Button plain)   a light action in a row or a line of text
//   - segmented control (InlineChoice)  one choice of a few, applied at once
//   - underline (Tabs, links in prose)  navigation only
export { default as ActionBar } from './ActionBar.svelte';
export { default as ActionPair } from './ActionPair.svelte';
export { default as Banner } from './Banner.svelte';
export { default as BarRow } from './BarRow.svelte';
export { default as Button } from './Button.svelte';
export { default as CharTile } from './CharTile.svelte';
export { default as ChatThread } from './ChatThread.svelte';
export { default as CheckGrid } from './CheckGrid.svelte';
export { default as CheckRow } from './CheckRow.svelte';
export { default as CheckTile } from './CheckTile.svelte';
export { default as ChoiceGrid } from './ChoiceGrid.svelte';
export { default as ChoiceList } from './ChoiceList.svelte';
export { default as CommentRow } from './CommentRow.svelte';
export { default as ConfirmSheet } from './ConfirmSheet.svelte';
export { default as CourseStream } from './CourseStream.svelte';
export { default as DateMark } from './DateMark.svelte';
export { default as DayBars } from './DayBars.svelte';
export { default as DayStack } from './DayStack.svelte';
export { default as DeckRow } from './DeckRow.svelte';
export { default as Dialog } from './Dialog.svelte';
export { default as DoneCheck } from './DoneCheck.svelte';
export { default as Donut } from './Donut.svelte';
export { default as Drawer } from './Drawer.svelte';
export { default as Face } from './Face.svelte';
export { default as FaceStack } from './FaceStack.svelte';
export { default as Field } from './Field.svelte';
export { default as FilterTabs } from './FilterTabs.svelte';
export { default as GradeRow } from './GradeRow.svelte';
export { default as GradeSplit } from './GradeSplit.svelte';
export { default as GradeTrail } from './GradeTrail.svelte';
export { default as Icon } from './Icon.svelte';
export { default as IconButton } from './IconButton.svelte';
export { default as IconTile } from './IconTile.svelte';
export { default as InlineChoice } from './InlineChoice.svelte';
export { default as KeyGrid } from './KeyGrid.svelte';
export { default as KoiField } from './KoiField.svelte';
export { default as LoadState } from './LoadState.svelte';
export { default as LotusMark } from './LotusMark.svelte';
export { default as MasteryRing } from './MasteryRing.svelte';
export { default as MemoryLine } from './MemoryLine.svelte';
export { default as Menu } from './Menu.svelte';
export { default as MenuItem } from './MenuItem.svelte';
export { default as MeterRow } from './MeterRow.svelte';
export { default as MonthDots } from './MonthDots.svelte';
export { default as Notice } from './Notice.svelte';
export { default as OtpField } from './OtpField.svelte';
export { default as PageHead } from './PageHead.svelte';
export { default as Panel } from './Panel.svelte';
export { default as PasswordField } from './PasswordField.svelte';
export { default as PointRow } from './PointRow.svelte';
export { default as PartsTree } from './PartsTree.svelte';
export { default as ProgressLine } from './ProgressLine.svelte';
export { default as ProgressRow } from './ProgressRow.svelte';
export { default as RadioList } from './RadioList.svelte';
export { default as RingMeter } from './RingMeter.svelte';
export { default as ResultHead } from './ResultHead.svelte';
export { default as RippleMark } from './RippleMark.svelte';
export { default as Row } from './Row.svelte';
export { default as ScreenKeyboard } from './ScreenKeyboard.svelte';
export { default as SearchField } from './SearchField.svelte';
export { default as Section } from './Section.svelte';
export { default as SectionHeading } from './SectionHeading.svelte';
export { default as Select } from './Select.svelte';
export { default as ServerRings } from './ServerRings.svelte';
export { default as ShareBar } from './ShareBar.svelte';
export { default as Sheet } from './Sheet.svelte';
export { default as Skeleton } from './Skeleton.svelte';
export { default as SliderRow } from './SliderRow.svelte';
export { default as StageBar } from './StageBar.svelte';
export { default as StageKey } from './StageKey.svelte';
export { default as StageMark } from './StageMark.svelte';
export { default as StageTotals } from './StageTotals.svelte';
export { default as StarRating } from './StarRating.svelte';
export { default as Stat } from './Stat.svelte';
export { default as StateNote } from './StateNote.svelte';
export { default as SortList } from './SortList.svelte';
export { default as Stepper } from './Stepper.svelte';
export { default as StreamStep } from './StreamStep.svelte';
export { default as StudyAllButton } from './StudyAllButton.svelte';
export { default as SwitchRow } from './SwitchRow.svelte';
export { default as TabBar } from './TabBar.svelte';
export { default as Tabs } from './Tabs.svelte';
export { default as Tag } from './Tag.svelte';
export { default as TagList } from './TagList.svelte';
export { default as Tooltip } from './Tooltip.svelte';
export { default as TrendLine } from './TrendLine.svelte';
export { default as UndoStrip } from './UndoStrip.svelte';
export { default as WordRow } from './WordRow.svelte';
export type { IconName } from './icons/lucide';
export { Resource, resource, type LoadGate, type LoadPhase, type ResourceOptions } from './resource.svelte';
export { orderTags, TAG_KINDS, TAG_MAX, type TagItem, type TagKind } from './tags';
export { longPress, LONG_PRESS_MS, type LongPressOptions } from './longPress';
export type { TreePart } from './partsTree';
