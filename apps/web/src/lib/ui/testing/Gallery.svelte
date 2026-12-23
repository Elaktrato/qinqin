<script lang="ts">
	// The component gallery (#98; the v0.11.0 library, #355): every library part in its variants and states, for
	// the gallery test and the screenshots (each <section data-gallery> is one screenshot, in qinqin Day and Night).
	// It lives in testing/ and no route imports it, so it never ships (notShipped.test.ts). Floating layers render
	// open by prop inside a transformed frame, which becomes the containing block of their fixed position.
	import ActionPair from '../ActionPair.svelte';
	import Button from '../Button.svelte';
	import ChatThread from '../ChatThread.svelte';
	import CheckGrid from '../CheckGrid.svelte';
	import ConfirmSheet from '../ConfirmSheet.svelte';
	import Donut from '../Donut.svelte';
	import DateMark from '../DateMark.svelte';
	import Face from '../Face.svelte';
	import FaceStack from '../FaceStack.svelte';
	import GradeRow from '../GradeRow.svelte';
	import ChoiceGrid from '../ChoiceGrid.svelte';
	import GradeSplit from '../GradeSplit.svelte';
	import IconTile from '../IconTile.svelte';
	import InlineChoice from '../InlineChoice.svelte';
	import MasteryRing from '../MasteryRing.svelte';
	import Notice from '../Notice.svelte';
	import ProgressLine from '../ProgressLine.svelte';
	import RadioList from '../RadioList.svelte';
	import Row from '../Row.svelte';
	import PointRow from '../PointRow.svelte';
	import SearchField from '../SearchField.svelte';
	import SectionHeading from '../SectionHeading.svelte';
	import Skeleton from '../Skeleton.svelte';
	import SliderRow from '../SliderRow.svelte';
	import StageBar from '../StageBar.svelte';
	import StageKey from '../StageKey.svelte';
	import StageMark from '../StageMark.svelte';
	import StateNote from '../StateNote.svelte';
	import Stepper from '../Stepper.svelte';
	import SortList from '../SortList.svelte';
	import SwitchRow from '../SwitchRow.svelte';
	import TabBar from '../TabBar.svelte';
	import TagList from '../TagList.svelte';
	import UndoStrip from '../UndoStrip.svelte';
	import type { ReauthOffer } from '../reauth';
	import type { Stage } from '#lib/stages/stages.ts';
	import Tag from '../Tag.svelte';
	import Dialog from '../Dialog.svelte';
	import Drawer from '../Drawer.svelte';
	import Field from '../Field.svelte';
	import PasswordField from '../PasswordField.svelte';
	import OtpField from '../OtpField.svelte';
	import CheckRow from '../CheckRow.svelte';
	import CheckTile from '../CheckTile.svelte';
	import Flag from '#lib/components/Flag.svelte';
	import Icon from '../Icon.svelte';
	import IconButton from '../IconButton.svelte';
	import Menu from '../Menu.svelte';
	import MenuItem from '../MenuItem.svelte';
	import Panel from '../Panel.svelte';
	import Section from '../Section.svelte';
	import Select from '../Select.svelte';
	import Sheet from '../Sheet.svelte';
	import Stat from '../Stat.svelte';
	import Banner from '../Banner.svelte';
	import Tabs from '../Tabs.svelte';
	import FilterTabs from '../FilterTabs.svelte';
	import Tooltip from '../Tooltip.svelte';
	import LoadState from '../LoadState.svelte';
	import { Resource } from '../resource.svelte';
	import { LUCIDE_NAMES, type IconName } from '../icons/lucide';
	import PitchLines from '#lib/speaking/PitchLines.svelte';
	import PitchAccentLine from '#lib/aids/PitchAccentLine.svelte';
	import type { ReadingPitch } from '#lib/pitch/answer.ts';
	import CourseStream from '../CourseStream.svelte';
	import DoneCheck from '../DoneCheck.svelte';
	import KoiField from '../KoiField.svelte';
	import StudyAllButton from '../StudyAllButton.svelte';
	import StageTotals from '../StageTotals.svelte';
	import LotusMark from '../LotusMark.svelte';
	import { LOTUS_SHAPES, type LotusStage } from '../lotus';
	import RippleMark from '../RippleMark.svelte';
	import ServerRings from '../ServerRings.svelte';
	import PageHead from '../PageHead.svelte';
	import DeckRow from '../DeckRow.svelte';
	import ActionBar from '../ActionBar.svelte';
	import StreamStep from '../StreamStep.svelte';
	import ChoiceList from '../ChoiceList.svelte';
	import ResultHead from '../ResultHead.svelte';
	import KeyGrid from '../KeyGrid.svelte';
	import ScreenKeyboard from '../ScreenKeyboard.svelte';
	import GradeTrail from '../GradeTrail.svelte';
	import { rippleDelays, seeded } from '../water';
	import CharTile from '../CharTile.svelte';
	import MemoryLine from '../MemoryLine.svelte';
	import MonthDots from '../MonthDots.svelte';
	import ShareBar from '../ShareBar.svelte';
	import TrendLine from '../TrendLine.svelte';
	import DayStack from '../DayStack.svelte';
	import RingMeter from '../RingMeter.svelte';
	import DayBars from '../DayBars.svelte';
	import BarRow from '../BarRow.svelte';
	import MeterRow from '../MeterRow.svelte';
	import PartsTree from '../PartsTree.svelte';
	import WordRow from '../WordRow.svelte';
	import ProgressRow from '../ProgressRow.svelte';
	import StarRating from '../StarRating.svelte';
	import CommentRow from '../CommentRow.svelte';

	const icons = Object.keys(LUCIDE_NAMES) as IconName[];
	const places: { id: string; label: string; href: string; icon: IconName }[] = [
		{ id: 'study', label: 'Study', href: '#study', icon: 'study' },
		{ id: 'read', label: 'Read', href: '#read', icon: 'reader' },
		{ id: 'dictionary', label: 'Dictionary', href: '#dictionary', icon: 'search' },
		{ id: 'progress', label: 'Progress', href: '#progress', icon: 'stats' },
		{ id: 'community', label: 'Community', href: '#community', icon: 'community' }
	];
	// The water (#357): the Main board's last 28 days (1 = a full day, 0 = none, -1 = vacation, the last one today) and
	// each day's random start within 3.2 s (seeded, so the gallery is the same every time).
	const LOTUS_STAGES = Object.keys(LOTUS_SHAPES) as LotusStage[];
	const waterDays = [
		1, 0.8, 0, 0.6, 1, 1, 0.3, 0, 0.9, 1, 0.5, 1, 0.7, 0, 1, 1, 0.4, 0.9, 1, 0, 0.6, 1, 1, 0.8, -1, 1, 0.9, 0.66
	];
	const waterDelays = rippleDelays(waterDays.length, seeded(20261127));
	// The Course board's steps: the middle of each node on the stream.
	const streamPoints = [
		{ x: 91, y: 39 },
		{ x: 195, y: 108 },
		{ x: 299, y: 177 },
		{ x: 195, y: 246 },
		{ x: 91, y: 315 }
	];
	// Speaking (#213): a model saying a 2nd then a 4th tone, and a take whose 4th tone falls too little, with a gap
	// where the voice stops between the syllables.
	const pitchTimes = Array.from({ length: 60 }, (_, i) => i * 0.01);
	// Japanese pitch-accent lines (#281): one word of each kind, a reading with two tagged accents, and the credit.
	const accentSource = { packId: 'unidic-pitch', name: 'UniDic accent types', license: 'BSD-3-Clause' };
	const accentSamples: ReadingPitch[] = [
		{
			reading: 'さくら',
			morae: ['さ', 'く', 'ら'],
			accents: [{ downstep: 0, kind: 'heiban', pattern: 'LHHH' }],
			source: accentSource
		},
		{
			reading: 'あめ',
			morae: ['あ', 'め'],
			accents: [{ downstep: 1, kind: 'atamadaka', pattern: 'HLL' }],
			source: accentSource
		},
		{
			reading: 'こころ',
			morae: ['こ', 'こ', 'ろ'],
			accents: [{ downstep: 2, kind: 'nakadaka', pattern: 'LHLL' }],
			source: accentSource
		},
		{
			reading: 'はし',
			morae: ['は', 'し'],
			accents: [{ downstep: 2, kind: 'odaka', pattern: 'LHL' }],
			source: accentSource
		}
	];
	const accentTagged: ReadingPitch[] = [
		{
			reading: 'いっぱい',
			morae: ['い', 'っ', 'ぱ', 'い'],
			accents: [
				{ downstep: 1, kind: 'atamadaka', pattern: 'HLLLL', tag: '副' },
				{ downstep: 0, kind: 'heiban', pattern: 'LHHHH', tag: '名' }
			],
			source: accentSource
		}
	];
	const pitchModel = pitchTimes.map((t) => ({
		time: t,
		st: t < 0.27 ? -3 + (t / 0.27) * 7 : t < 0.33 ? null : 5 - ((t - 0.33) / 0.27) * 9
	}));
	const pitchTake = pitchTimes.map((t) => ({
		time: t,
		st: t < 0.25 ? -2 + (t / 0.25) * 5 : t < 0.34 ? null : 3 - ((t - 0.34) / 0.26) * 3
	}));
	const tabs = [
		{ id: 'overview', label: 'Overview' },
		{ id: 'characters', label: 'Characters' },
		{ id: 'week', label: 'Week' }
	];
	const longTabs = [
		'Reviews',
		'Practice',
		'Reading',
		'Journal',
		'Writing',
		'Grammar',
		'Lessons',
		'Tone pairs',
		'Measure words'
	].map((label) => ({ id: label.toLowerCase().replace(' ', '-'), label }));
	let word = $state('学习');
	let grouping = $state('level');
	const groupings = [
		{ value: 'level', label: 'HSK level' },
		{ value: 'grade', label: 'Grade' },
		{ value: 'frequency', label: 'Frequency' }
	];
	let sortable = $state([
		{ id: 1, name: 'Chinese', sub: 'App in English · 2,140 cards' },
		{ id: 2, name: 'Japanese', sub: 'App in English · 1,310 cards' },
		{ id: 3, name: 'Japanese: kana only', sub: 'App in 日本語 · 92 cards' }
	]);
	let newPerDay = $state(15);
	let retention = $state(90);
	let toneColours = $state(true);
	let sandhi = $state(false);
	let role = $state('member');
	let order = $state('mixed');
	let strict = $state('normal');
	let kinds = $state(['word', 'meaning', 'tones']);
	let query = $state('');
	let password = $state('correct-horse-7!');
	let otp = $state('481');
	let learning = $state({ zh: true, ja: false });
	let looked = $state([true, false]);
	const marks: [string, Stage][] = [
		['学', 'mastered'],
		['习', 'mature'],
		['故', 'young'],
		['乡', 'learning'],
		['你', 'new'],
		['龍', 'none']
	];
	const grades = [
		{ id: 1, tone: 'again' as const, label: 'Again', detail: '<1m' },
		{ id: 2, tone: 'hard' as const, label: 'Hard', detail: '6m' },
		{ id: 3, tone: 'good' as const, label: 'Good', detail: '3d' },
		{ id: 4, tone: 'easy' as const, label: 'Easy', detail: '8d' }
	];
	const offerAll: ReauthOffer = {
		password: true,
		code: 'code',
		passkey: true,
		providers: [
			{ slug: 'google', name: 'Google' },
			{ slug: 'x', name: 'X' }
		],
		available: true
	};
	const offerPassword: ReauthOffer = { password: true, code: 'none', passkey: false, providers: [], available: true };
	const offerProvider: ReauthOffer = {
		password: false,
		code: 'recovery',
		passkey: false,
		providers: [{ slug: 'google', name: 'Google' }],
		available: true
	};
	const offerNone: ReauthOffer = { password: false, code: 'none', passkey: false, providers: [], available: false };
	const noop = () => {};
	const noPasskey = async () => null;
	// LoadState (#403): one resource in each state. A loader that throws at once settles before the first paint, so
	// the written gallery shows every state without waiting.
	const failing = (status: number, code?: string) => (): never => {
		throw Object.assign(new Error(`HTTP ${status}`), { status, code });
	};
	const words = ['学习', '故乡', '你好'];
	const loadLoading = new Resource<string[]>(() => new Promise(() => {}));
	void loadLoading.load();
	const loadReady = new Resource<string[]>(failing(500));
	loadReady.set(words);
	const loadEmpty = new Resource<string[]>(failing(500));
	loadEmpty.set([]);
	const loadError = new Resource<string[]>(failing(500));
	void loadError.load();
	const loadOff = new Resource<string[]>(failing(500), { gate: () => 'off' });
	void loadOff.load();
	const loadNoWorkspace = new Resource<string[]>(failing(500), { gate: () => 'no-workspace' });
	void loadNoWorkspace.load();
	const loadNotFound = new Resource<string[]>(failing(404));
	void loadNotFound.load();
	const loadStale = new Resource<string[]>(failing(503));
	loadStale.set(words);
	void loadStale.reload();
	const loadStates: [string, Resource<string[]>][] = [
		['Loading', loadLoading],
		['Ready', loadReady],
		['Empty', loadEmpty],
		['Error', loadError],
		['Switched off', loadOff],
		['No workspace', loadNoWorkspace],
		['Not found', loadNotFound],
		['Refresh failed', loadStale]
	];
</script>

<div class="gallery">
	<section data-gallery="Button ActionPair">
		<SectionHeading text="Buttons" />
		<div class="phone">
			<Button variant="primary" wide>Show answer</Button>
			<Button wide>Find a shared deck</Button>
			<div class="row">
				<Button variant="plain">Bring cards from Anki</Button>
				<Button icon="add">Add to deck</Button>
				<Button variant="filled">Sign in</Button>
			</div>
			<div class="row">
				<Button disabled>Disabled</Button>
				<Button busy variant="primary">Saving</Button>
				<Button tone="danger">Delete deck</Button>
			</div>
			<ActionPair
				quiet={{ label: 'Leave group', onclick: noop }}
				danger={{ label: 'Delete group', onclick: noop }}
			/>
		</div>
	</section>

	<section data-gallery="IconButton">
		<SectionHeading text="Icon buttons and a tooltip" />
		<div class="row tall">
			<IconButton label="Search" icon="search" />
			<IconButton label="Play pronunciation" icon="sound" tone="accent" />
			<IconButton label="Send" icon="arrow-up" tone="filled" />
			<IconButton label="Play the model" icon="sound" tone="soft" />
			<IconButton label="Record" icon="mic" tone="record" />
			<IconButton label="Stop recording" icon="stop" tone="record" />
			<IconButton label="Bookmark" icon="bookmark" pressed />
			<IconButton label="Delete" icon="delete" disabled />
			<IconButton label="Notifications, 3 new" icon="bell" dot />
			<Tooltip text="Home" open>
				<IconButton label="Home (tooltip open)" icon="home" tooltip={false} />
			</Tooltip>
		</div>
	</section>

	<section data-gallery="SectionHeading Section Panel">
		<SectionHeading text="Section headings and sections" />
		<div class="phone">
			<SectionHeading text="In “Study all”" level={3} />
			<SectionHeading text="HSK 1–3 · 412 of 900" level={3}>
				{#snippet actions()}<Button variant="plain">Change</Button>{/snippet}
			</SectionHeading>
			<Section title="Meanings" level={3}>
				<p>to study; to learn</p>
			</Section>
			<Section title="Characters" level={3}>
				{#snippet actions()}<IconButton label="Edit characters" icon="edit" size="s" />{/snippet}
				<p>学 习</p>
			</Section>
			<Panel raised><p>A raised inset: the one box that needs a reason.</p></Panel>
		</div>
	</section>

	<section data-gallery="Row DateMark">
		<SectionHeading text="Rows" />
		<div class="phone">
			<Row label="What you already know" value="HSK 1" href="#known" />
			<Row label="Scheduling and leeches" sub="Fitted two weeks ago" value="Adjusted" href="#scheduling" />
			<Row label="Make them choose a new password" sub="At their next sign-in" onclick={noop} />
			<Row label="Delete account and data" onclick={noop} danger />
			<Row label="Flashcards and drills" value="46 due" tone="good" />
			<Row label="Journal corrections" value="Saved, sent later" />
			<Row label="学习" lang="zh-Hans" sub="xuéxí · to study" href="#entry">
				{#snippet trail()}<MasteryRing value={74} size="s" />{/snippet}
			</Row>
			<Row label="Mei" sub="Studied 20 minutes today" href="#mei">
				{#snippet lead()}<Face name="Mei" />{/snippet}
			</Row>
			<Row label="今天我去了超市" lang="zh-Hans" sub="1 correction · 42 characters" href="#journal">
				{#snippet lead()}<DateMark day="2026-11-26" />{/snippet}
			</Row>
			<Row label="Disabled link" href="#off" disabled />
			<Row label="Grammar (the page you are on)" href="#grammar" current />
		</div>
	</section>

	<section data-gallery="PointRow">
		<SectionHeading text="Grammar points (stacked, a check when done)" />
		<div class="phone">
			<PointRow
				pattern="〜た"
				lang="ja"
				meaning="did (plain past)"
				note="Same point as 〜た: the past (Level N5 · First sentences)"
				href="#ta"
				done="Done"
			/>
			<PointRow
				pattern="〜ながら（while）"
				lang="ja"
				meaning="while doing"
				href="#nagara"
				value="due"
				tone="accent"
			/>
			<PointRow pattern="全然〜ない" lang="ja" meaning="not at all" href="#zenzen" />
		</div>
	</section>

	<section data-gallery="SortList">
		<SectionHeading text="Your order (drag or move up and down)" />
		<div class="phone">
			<SortList
				items={sortable}
				key={(w) => w.id}
				name={(w) => w.name}
				label="Workspaces"
				onmove={(id, index) => {
					const from = sortable.findIndex((w) => w.id === id);
					const next = [...sortable];
					const [moved] = next.splice(from, 1);
					next.splice(index, 0, moved);
					sortable = next;
				}}
			>
				{#snippet row(w)}<Row label={w.name} sub={w.sub} href={`#ws-${w.id}`} chevron={false} />{/snippet}
			</SortList>
		</div>
	</section>

	<section data-gallery="SwitchRow RadioList CheckGrid InlineChoice Stepper SliderRow">
		<SectionHeading text="Controls in rows" />
		<div class="phone">
			<Stepper
				label="New words a day"
				sub="About 46 reviews a day after a month"
				bind:value={newPerDay}
				min={0}
				max={50}
				step={5}
				lessLabel="Fewer"
				moreLabel="More"
			/>
			<Stepper label="At the lower end" value={0} min={0} max={10} lessLabel="Fewer" moreLabel="More" />
			<Stepper
				big
				label="Reviews a day"
				sub="reviews"
				value={50}
				min={1}
				max={9999}
				step={10}
				lessLabel="Less"
				moreLabel="More"
			/>
			<SliderRow
				label="How much to remember"
				bind:value={retention}
				min={80}
				max={97}
				format={(n) => `${n}%`}
				note="Fewer reviews, a little more forgetting"
			/>
			<InlineChoice
				label="New cards come"
				bind:value={order}
				options={[
					{ value: 'mixed', label: 'Mixed' },
					{ value: 'after', label: 'After reviews' },
					{ value: 'before', label: 'Before' }
				]}
			/>
			<InlineChoice
				label="How strict"
				sub="The feedback is a guide: you grade yourself"
				bind:value={strict}
				options={[
					{ value: 'easy', label: 'Easy' },
					{ value: 'normal', label: 'Normal' },
					{ value: 'strict', label: 'Strict' }
				]}
			/>
			<SwitchRow
				label="Colour the tones"
				sub="Pinyin and characters in four tone colours"
				bind:checked={toneColours}
			/>
			<SwitchRow
				label="Show tone changes"
				sub="Mark where 不, 一 and 3-3 pairs change tone"
				bind:checked={sandhi}
			/>
			<SwitchRow label="Switched off by the server" checked={false} disabled />
			<SectionHeading text="Server role" level={3} />
			<RadioList
				label="Server role"
				bind:value={role}
				options={[
					{ value: 'member', label: 'Member', sub: 'Studies, reads and joins groups' },
					{ value: 'admin', label: 'Administrator', sub: 'Runs this server' },
					{ value: 'guest', label: 'Guest', sub: 'Not on this server', disabled: true }
				]}
			/>
			<SectionHeading text="In “Study all”" level={3} />
			<CheckGrid
				label="In “Study all”"
				bind:values={kinds}
				options={[
					{ value: 'word', label: 'Word' },
					{ value: 'meaning', label: 'Meaning → word' },
					{ value: 'write', label: 'Write it' },
					{ value: 'tones', label: 'Tones' },
					{ value: 'listen', label: 'Listen' },
					{ value: 'grammar', label: 'Grammar', disabled: true }
				]}
			/>
			<SectionHeading text="New in this chapter" level={3} />
			<CheckGrid
				label="New in this chapter"
				columns={1}
				options={[
					{ value: '1', label: '萧索', lang: 'zh-Hans', sub: 'xiāosuǒ · ×3 · New' },
					{ value: '2', label: '荒村', lang: 'zh-Hans', sub: 'huāngcūn · ×2 · Learning' }
				]}
			/>
		</div>
	</section>

	<section data-gallery="Tabs">
		<SectionHeading text="Underline tabs" />
		<div class="phone">
			<Tabs
				label="Progress views"
				tabs={[
					{ id: 'overview', label: 'Overview' },
					{ id: 'characters', label: 'Characters' },
					{ id: 'forecast', label: 'Forecast' },
					{ id: 'goals', label: 'Goals' }
				]}
				selected="characters"
				fill
			/>
			<Tabs label="Stats views" {tabs} selected="overview">
				{#snippet panel(id)}<p>Panel: {id}</p>{/snippet}
			</Tabs>
			<Tabs label="Stats pages" tabs={tabs.map((t) => ({ ...t, href: `#${t.id}` }))} selected="week" />
			<!-- The scrollable mode (#487): one row wider than the phone, the selected tab brought into view. -->
			<Tabs label="Pack types" tabs={longTabs} selected="grammar" scroll />
		</div>
	</section>

	<section data-gallery="FilterTabs">
		<SectionHeading text="Toggle tabs" />
		<div class="phone">
			<FilterTabs
				label="Activity types"
				items={longTabs.map((tab, i) => ({
					...tab,
					count: i === 0 ? 4 : 0,
					name: `${tab.label}, ${i === 0 ? 4 : 0} points`
				}))}
				pressed={['reviews', 'practice', 'reading', 'journal']}
				ontoggle={() => {}}
			/>
		</div>
	</section>

	<section data-gallery="Field SearchField Select">
		<SectionHeading text="Fields, search and selects" />
		<div class="phone">
			<SearchField label="Search in this deck" placeholder="Search in this deck" bind:value={query} />
			<Field label="User name or email" value="elak" autocomplete="username" />
			<Field label="Password" type="password" bind:value={password}>
				{#snippet end()}<IconButton label="Show the password" icon="display" size="s" />{/snippet}
			</Field>
			<Field label="Type the word" bind:value={word} hint="Pinyin with tone numbers works too" />
			<Field label="Email" value="mei@" error="Not an email address" />
			<Field label="Note" multiline value="A note about this word." />
			<Select label="Group by" bind:value={grouping} options={groupings} />
			<Select label="Sort" value="a" options={[{ value: 'a', label: 'A' }]} error="Choose a sort order" />
			<Select label="Disabled" value="a" options={[{ value: 'a', label: 'A' }]} disabled />
		</div>
	</section>

	<section data-gallery="PasswordField OtpField CheckTile">
		<SectionHeading text="Sign in and setup" />
		<div class="phone">
			<PasswordField label="Password" bind:value={password} autocomplete="current-password" />
			<OtpField label="Code from your authenticator app" bind:value={otp} />
			<OtpField label="Code from the email" value="270" error="That code is not right. 2 attempts left." />
			<div class="tiles" role="group" aria-label="What are you learning?">
				<CheckTile label="Chinese" bind:checked={learning.zh}>
					{#snippet lead()}<Flag code="zh" size={34} decorative />{/snippet}
				</CheckTile>
				<CheckTile label="Japanese" bind:checked={learning.ja}>
					{#snippet lead()}<Flag code="ja" size={34} decorative />{/snippet}
				</CheckTile>
			</div>
		</div>
	</section>

	<section data-gallery="Tag TagList">
		<SectionHeading text="Tags" />
		<div class="phone">
			<TagList
				tags={[
					{ kind: 'own', label: 'Travel' },
					{ kind: 'wordKind', label: 'noun' },
					{ kind: 'level', label: '≈ HSK 3' }
				]}
				label="Tags"
			/>
			<TagList
				tags={[
					{ kind: 'own', label: 'Book: 故乡', lang: 'zh-Hans' },
					{ kind: 'level', label: 'HSK 2' },
					{ kind: 'frequency', label: 'Top 500' },
					{ kind: 'wordKind', label: 'verb' }
				]}
				label="Tags, collapsed"
			/>
			<div class="row">
				<Tag>new</Tag>
				<Tag tone="accent">Travel</Tag>
			</div>
		</div>
	</section>

	<section data-gallery="StageMark StageKey MasteryRing StageBar StageTotals Donut Tokens">
		<SectionHeading text="Stages: marks, rings, bars and the donut" />
		<div class="phone">
			<StageKey label="Stages" stages={['none', 'new', 'learning', 'young', 'mature', 'mastered']} />
			<div class="row">
				{#each marks as [glyph, stage] (glyph)}<StageMark
						{glyph}
						{stage}
						lang="zh-Hans"
						href="#c-{glyph}"
					/>{/each}
			</div>
			<div class="row">
				<MasteryRing value={74} href="#stats" />
				<MasteryRing value={92} />
				<MasteryRing value={12} />
				<MasteryRing value={0} />
				<MasteryRing value={55} size="s" />
				<MasteryRing value={88} size="s" />
			</div>
			<StageBar
				label="HSK 1"
				counts={{ new: 40, learning: 60, young: 90, mature: 150, mastered: 60, none: 100 }}
				height={4}
			/>
			<StageBar label="HSK 2" counts={{ learning: 10, young: 5 }} total={300} />
			<StageBar label="HSK 3" counts={{}} />
			<StageTotals
				label="What you're studying"
				counts={{ new: 335, learning: 1190, young: 559, mature: 370, mastered: 20 }}
			/>
			<div class="row">
				<Donut
					label="Characters: 412 of 900 in HSK 1–3 at Mature or better"
					value="412"
					caption="of 900"
					total={900}
					segments={[
						{ label: 'Mastered', value: 180, tone: 'mastered' },
						{ label: 'Mature', value: 232, tone: 'mature' },
						{ label: 'Young', value: 120, tone: 'young' },
						{ label: 'Learning', value: 80, tone: 'learning' },
						{ label: 'New', value: 40, tone: 'new' }
					]}
					href="#map"
				/>
				<Donut
					label="Time this week by area"
					value="3 h"
					caption="52 min"
					segments={[
						{ label: 'Cards', value: 120, tone: 'chart-1' },
						{ label: 'Reading', value: 70, tone: 'chart-2' },
						{ label: 'Journal', value: 30, tone: 'chart-3' },
						{ label: 'Drills', value: 12, tone: 'chart-4' }
					]}
				/>
			</div>
			<ul class="row swatches" aria-label="Chart series">
				{#each [1, 2, 3, 4] as n (n)}
					<li><span class="swatch chart-{n}" aria-hidden="true"></span>Series {n}</li>
				{/each}
			</ul>
		</div>
	</section>

	<section data-gallery="GradeRow">
		<SectionHeading text="Grade row" />
		<div class="phone">
			<GradeRow label="Grade this card" items={grades} suggested={3} onpick={noop} />
			<GradeRow
				label="Grade this card again"
				items={grades.map((g) => ({ ...g, note: 'your grade' }))}
				suggested={3}
				chosen={1}
				onpick={noop}
			/>
			<GradeRow label="Grading" items={grades} busy onpick={noop} />
		</div>
	</section>

	<section data-gallery="ChoiceGrid">
		<SectionHeading text="Answer choices" />
		<div class="phone">
			<ChoiceGrid
				label="Pick the word"
				big
				lang="zh-Hans"
				choices={[
					{ value: '故乡', key: { key: '1', text: '1' } },
					{ value: '家乡', key: { key: '2', text: '2' } },
					{ value: '故事', key: { key: '3', text: '3' } },
					{ value: '乡下', key: { key: '4', text: '4' } }
				]}
				onpick={noop}
			/>
			<ChoiceGrid
				label="Answered"
				big
				lang="zh-Hans"
				answered
				right="故乡"
				picked="家乡"
				choices={[{ value: '故乡' }, { value: '家乡' }, { value: '故事' }, { value: '乡下' }]}
				onpick={noop}
			/>
			<ChoiceGrid
				label="Three columns"
				columns={3}
				big
				lang="zh-Hans"
				choices={[{ value: '了' }, { value: '过' }, { value: '着' }]}
				onpick={noop}
			/>
		</div>
	</section>

	<section data-gallery="GradeSplit">
		<SectionHeading text="Grade split" />
		<div class="phone">
			<GradeSplit
				items={[
					{ tone: 'again', label: 'Again', count: 2 },
					{ tone: 'hard', label: 'Hard', count: 3 },
					{ tone: 'good', label: 'Good', count: 12 },
					{ tone: 'easy', label: 'Easy', count: 3 }
				]}
			/>
		</div>
	</section>

	<section data-gallery="Face FaceStack">
		<SectionHeading text="Faces" />
		<div class="row">
			<Face name="Mei" size="xs" />
			<Face name="Jonas" size="s" />
			<Face name="Lina" />
			<Face name="Kenji" size="l" />
			<Face name="Ana" size="xl" />
			<Face name="Émile" size="xxl" alt="Émile" />
			{#each [0, 1, 2, 3] as tint (tint)}<Face name="T" {tint} />{/each}
			<FaceStack
				label="Mei, Jonas, Lina and 3 others"
				people={[
					{ name: 'Mei' },
					{ name: 'Jonas' },
					{ name: 'Lina' },
					{ name: 'Kenji' },
					{ name: 'Ana' },
					{ name: 'Bo' }
				]}
			/>
		</div>
		<div class="row">
			<Face name="故乡" shape="book" lang="zh-Hans" />
			<Face name="小猫钓鱼" shape="book" lang="zh-Hans" />
			<Face name="学校の本" shape="book" lang="ja" />
		</div>
	</section>

	<section data-gallery="TabBar">
		<SectionHeading text="Bottom bar" />
		<div class="phone">
			<TabBar label="Main" items={places} current="read" />
		</div>
		<div class="phone">
			<TabBar
				label="Main, with More"
				items={places.slice(0, 4)}
				current="more"
				more={{ label: 'More', expanded: false, onclick: noop }}
			/>
		</div>
	</section>

	<section data-gallery="IconTile">
		<SectionHeading text="Icon grid tiles" />
		<div class="tiles">
			<IconTile label="Cards" icon="study" href="#cards" badge="48" badgeLabel="48 due" />
			<IconTile label="Grammar" icon="grammar" href="#grammar" />
			<IconTile label="Reader" icon="reader" href="#reader" badge="2" badgeLabel="2 new" />
			<IconTile label="Journal" icon="journal" href="#journal" />
			<IconTile label="Progress" icon="stats" href="#progress" />
			<IconTile label="Settings" icon="settings" href="#settings" />
		</div>
		<div class="row">
			<IconTile label="Course" icon="map" href="#course" size="small" />
			<IconTile label="Drills" icon="repeat" href="#drills" size="small" />
			<IconTile label="Cards" icon="study" href="#cards" size="small" />
		</div>
		<div class="row" role="toolbar" aria-label="Word actions">
			<IconTile
				label="Deck"
				name="Add to a deck (already in 2)"
				icon="deck"
				size="small"
				tone="muted"
				onclick={() => {}}
			/>
			<IconTile label="Sentence" name="Save this sentence" icon="sentence" size="small" onclick={() => {}} />
			<IconTile label="Entry" name="Open the entry" icon="entry" href="#entry" size="small" />
		</div>
	</section>

	<section data-gallery="WordRow CheckRow CharTile PartsTree MemoryLine MeterRow">
		<SectionHeading text="Dictionary: rows, the character strip, parts and stats" />
		<div class="phone">
			<CheckRow
				label="讨价还价"
				word
				lang="zh-Hans"
				text="to haggle"
				sub="Reader · ×3 · last 3 Dec"
				value="No card"
				tone="accent"
				bind:checked={looked[0]}
			>
				{#snippet trail()}<IconButton label="Open 讨价还价" icon="entry" href="#entry" />{/snippet}
			</CheckRow>
			<CheckRow
				label="便宜"
				word
				lang="zh-Hans"
				text="cheap"
				sub="search · last 2 Dec"
				value="In study"
				bind:checked={looked[1]}
			>
				{#snippet trail()}<IconButton label="Open 便宜" icon="entry" href="#entry" />{/snippet}
			</CheckRow>
			<WordRow
				word="故乡"
				lang="zh-Hans"
				href="#entry"
				reading="gùxiāng"
				gloss="hometown; native place"
				ring={{ value: 74, stage: 'mature' }}
				tags={[
					{ kind: 'level', label: 'HSK 3' },
					{ kind: 'frequency', label: '#2,140' },
					{ kind: 'own', label: 'In 2 decks' },
					{ kind: 'own', label: 'Note' }
				]}
			/>
			<WordRow
				word="古巷"
				lang="zh-Hans"
				href="#entry"
				reading="gǔxiàng"
				gloss="old lane; ancient alley"
				ring={{ value: 0, stage: 'none' }}
				tags={[{ kind: 'frequency', label: '#31,870' }]}
			/>
			<div class="row">
				<CharTile glyph="故" reading="gù" stage="mature" href="#c" lang="zh-Hans" />
				<CharTile glyph="古" reading="gǔ" stage="young" href="#c" lang="zh-Hans" />
				<CharTile glyph="顾" reading="gù" stage="new" href="#c" lang="zh-Hans" />
				<CharTile glyph="鼓" reading="gǔ" stage="none" href="#c" lang="zh-Hans" />
			</div>
			<PartsTree
				root="故"
				label="Parts of 故"
				lang="zh-Hans"
				parts={[
					{
						glyph: '古',
						meaning: 'old',
						href: '#p',
						parts: [
							{ glyph: '十', meaning: 'ten', href: '#p' },
							{ glyph: '口', meaning: 'mouth', href: '#p' }
						]
					},
					{ glyph: '攵', meaning: 'tap', href: '#p' }
				]}
			/>
			<MemoryLine
				label="Memory rose from 20 to 86 percent, with two lapses"
				points={[20, 34, 45, 52, 30, 48, 60, 68, 74, 55, 70, 79, 83, 86].map((value, i) => ({
					value,
					lapse: i === 4 || i === 9
				}))}
			/>
			<MeterRow label="Reading" value={95} stage="mastered" valueText="95%" />
			<MeterRow label="Tone" value={52} stage="young" valueText="52%" />
			<MeterRow
				label="故意"
				lang="zh-Hans"
				value={41}
				stage="learning"
				valueText="41% · Learning"
				href="#entry"
			/>
		</div>
	</section>

	<section data-gallery="ProgressRow StarRating CommentRow">
		<SectionHeading text="Community: progress, stars and comments" />
		<div class="phone">
			<ProgressRow label="Mei" sub="100 of 100 reviews" value={100} max={100} valueText="Done" done href="#mei">
				{#snippet lead()}<Face name="Mei" size="m" />{/snippet}
			</ProgressRow>
			<ProgressRow label="Elak (you)" sub="Reviews" value={64} max={80} valueText="64 of 80">
				{#snippet lead()}<Face name="Elak" size="m" />{/snippet}
			</ProgressRow>
			<div class="row">
				<StarRating label="Your rating" value={4} starLabel={(n) => `${n} stars`} onchange={() => {}} />
				<StarRating label="4.6 of 5 from 23 ratings" value={4.6} />
			</div>
			<CommentRow
				name="Mei"
				meta="2 days ago"
				text={'Exactly the words I needed at the market.\nThe measure words are a nice touch.'}
			>
				{#snippet lead()}<Face name="Mei" size="m" />{/snippet}
				{#snippet metaExtra()}<StarRating label="5 of 5" value={5} />{/snippet}
				{#snippet actions()}<Button variant="plain">Reply</Button><Button variant="plain" tone="muted">
						Report
					</Button>{/snippet}
				{#snippet replies()}
					<CommentRow reply name="Ana (author)" meta="yesterday" text="Thanks! Fruit names are coming next.">
						{#snippet lead()}<Face name="Ana" size="s" />{/snippet}
					</CommentRow>
				{/snippet}
			</CommentRow>
			<CommentRow name="Sam" meta="today" note="Reported by you · hidden until an admin looks at it" text="…">
				{#snippet lead()}<Face name="Sam" size="m" />{/snippet}
			</CommentRow>
		</div>
	</section>

	<section data-gallery="TrendLine ShareBar MonthDots DayStack">
		<SectionHeading text="Progress: reviews, time, the month and the forecast" />
		<div class="phone">
			<TrendLine
				label="Reviews a day over 30 days, from 0 to 81, 46 on average"
				average={46}
				points={[
					38, 52, 0, 41, 66, 58, 30, 45, 61, 49, 0, 55, 72, 44, 39, 50, 63, 81, 47, 35, 0, 58, 66, 52, 44, 40,
					61, 57, 49, 34
				].map((value, i) => ({ value, tip: `${30 - i} days ago: ${value} reviews` }))}
			/>
			<ShareBar
				label="Time this week by area"
				parts={[
					{ label: 'Flashcards', value: 118, text: '1 h 58 min' },
					{ label: 'Reading', value: 64, text: '1 h 4 min' },
					{ label: 'Grammar', value: 28, text: '28 min' },
					{ label: 'Journal', value: 22, text: '22 min' }
				]}
			/>
			<MonthDots
				label="November: goal met on 22 of 27 days"
				weekdays={['M', 'T', 'W', 'T', 'F', 'S', 'S']}
				cells={[
					-2, -2, -2, -2, -2, 1, 0.8, 0, 0.6, 1, 1, 0.3, 0, 0.9, 1, 0.5, 1, 0.7, 0, 1, 1, 0.4, 0.9, 1, 0, 0.6,
					1, 1, 0.8, -1, 1, 0.66, -3, -3, -3
				].map((v, i) => ({
					day: v <= -2 && i < 5 ? null : `2026-11-${String(i - 4).padStart(2, '0')}`,
					future: v === -3,
					today: i === 31,
					vacation: v === -1,
					share: Math.max(0, v),
					tip: `${Math.round(Math.max(0, v) * 100)}% of the goal`
				}))}
			/>
			<DayStack
				label="Reviews due a day for the next 14 days; busiest 71; the exam is on day 12"
				offLabel="off"
				keyLabel="Key"
				names={{ mature: 'Mature', young: 'Young', learning: 'Learning', fresh: 'New' }}
				marker={{ key: 'd11', label: 'Exam' }}
				days={Array.from({ length: 14 }, (_, i) => ({
					key: `d${i}`,
					label: i === 0 ? 'Today' : ['T', 'F', 'S', 'S', 'M', 'T', 'W'][i % 7],
					tip: `day ${i}`,
					today: i === 0,
					vacation: i === 9 || i === 10,
					mature: 30 - i,
					young: 22 - i,
					learning: i % 3,
					fresh: 10
				}))}
			/>
		</div>
	</section>

	<section data-gallery="RingMeter DayBars BarRow">
		<SectionHeading text="Goals, your week and milestones: rings, day bars and bar rows" />
		<div class="phone">
			<div style="display: flex; align-items: center; gap: 12px">
				<RingMeter label="Main goal: 34 of 50 reviews" value={0.68} />
				{#each [1, 1, 0.6, 1, 0, 1, 0.68] as v, i (i)}<RingMeter
						size="s"
						label={`Day ${i + 1}: ${Math.round(v * 100)}% of the main goal`}
						value={v}
						off={i === 4}
					/>{/each}
			</div>
			<DayBars
				label="Activity this week by day"
				days={[32, 48, 0, 41, 26, 55, 30].map((value, i) => ({
					key: `d${i}`,
					label: ['Mon', 'Tue', 'Wed', 'Thu', 'Fri', 'Sat', 'Sun'][i],
					tip: `Day ${i + 1}: ${value} points`,
					value,
					today: i === 6
				}))}
			/>
			<BarRow label="Read 20 minutes" value="12 of 20 min" share={0.6} onclick={noop} />
			<BarRow label="1 journal entry" value="Done" tone="good" share={1} onclick={noop} />
			<BarRow
				label="HSK 4 by 21 December"
				value="24 days left"
				share={0.81}
				sub="1,284 of 1,584 words · 13 new a day would make it"
				href="#plan"
			/>
			<BarRow label="30-day streak" value="6 days to go" share={0.8} />
		</div>
	</section>

	<section data-gallery="StudyAllButton">
		<SectionHeading text="Study all, with the koi in its fill" />
		<div class="phone">
			<StudyAllButton label="Study all" count="64" name="Study all, 64 cards" onclick={noop} />
			<StudyAllButton
				label="Study all"
				size="hub"
				sub="48 cards · 6 drills · 3 grammar"
				onclick={noop}
				still
				logo="M540 90a450 450 0 1 0 0.1 0z"
			/>
			<StudyAllButton
				label="Study all"
				count="0"
				name="Study all, nothing due"
				onclick={noop}
				koi={false}
				disabled
			/>
		</div>
	</section>

	<section data-gallery="ChatThread">
		<SectionHeading text="Chat thread" />
		<div class="phone">
			<ChatThread
				label="Your questions about this sentence"
				messages={[
					{
						id: 1,
						who: 'Tutor',
						mine: false,
						text: 'With two actions in a row, 了 goes after the second one: 去超市买了.'
					},
					{ id: 2, who: 'You', mine: true, text: 'But can I ever say 我去了超市? Is that wrong on its own?' },
					{
						id: 3,
						who: 'Tutor',
						mine: false,
						text: 'On its own it’s fine: 我去了超市 means “I went to the supermarket.”',
						note: 'Answered by the server’s AI tutor'
					},
					{
						id: 4,
						who: 'You',
						mine: true,
						text: '太贵了！便宜一点儿吧。',
						lang: 'zh-Hans',
						note: 'Natural. You could also say 能便宜点儿吗？',
						noteTone: 'good'
					}
				]}
			/>
			<ChatThread
				block
				label="Talk"
				messages={[
					{ id: 1, who: 'Partner', mine: false, text: '你好！你今天想买什么？', lang: 'zh-Hans' },
					{ id: 2, who: 'You', mine: true, text: '我想买三斤苹果。多少钱？', lang: 'zh-Hans' }
				]}
			>
				{#snippet body(m)}<p class="gallery-para">{m.text}</p>{/snippet}
			</ChatThread>
		</div>
	</section>

	<section data-gallery="ProgressLine">
		<SectionHeading text="Progress lines" />
		<div class="phone">
			<ProgressLine label="Session progress" value={7} max={20} text="7/20" showText />
			<ProgressLine label="Lesson steps" value={2} max={4} steps text="2 of 4" showText />
			<ProgressLine label="Setup" value={2} max={4} steps dots text="Step 2 of 4" />
		</div>
	</section>

	<section data-gallery="StateNote Skeleton Notice UndoStrip Banner">
		<SectionHeading text="States, notices and banners" />
		<div class="phone">
			<StateNote
				kind="empty"
				title="No cards yet"
				text="Start with a deck made for your level, or add words while you read."
				action={{ label: 'Add the HSK 1 deck', href: '#hsk1' }}
			/>
			<StateNote
				kind="empty"
				layout="inline"
				title="Nothing to study right now"
				text="You’re done for today. 12 cards come back in 3 hours."
				action={{ label: 'Practise anyway', onclick: noop }}
			/>
			<StateNote kind="error" layout="inline" action={{ label: 'Try again', onclick: noop }} />
			<StateNote
				kind="off"
				layout="inline"
				title="Journal is switched off"
				action={{ label: 'Open Settings', href: '#features' }}
			/>
			<StateNote kind="no-workspace" layout="inline" action={{ label: 'Choose', onclick: noop }} />
			<StateNote kind="not-found" layout="inline" action={{ label: 'Back to search', href: '#search' }} />
			<Skeleton />
			<Skeleton shape="text" count={4} />
			<Skeleton shape="grid" count={3} />
			<Notice
				title="You’re offline"
				text="Cards, the dictionary and downloaded books still work. 23 reviews will sync when you’re back."
			/>
			<UndoStrip message="Card suspended" onaction={noop} floating={false} duration={0} />
			<Banner heading="New version" actionLabel="Reload" onaction={noop} dismissLabel="Dismiss" ondismiss={noop}>
				<p>qinqin 0.11.1 is ready.</p>
			</Banner>
			<Banner tone="important" heading="Maintenance">
				<p>Read-only until 22:30. Your reviews wait on this phone.</p>
			</Banner>
			<Banner
				heading="Mei nudged you"
				actionLabel="Study now"
				actionHref="#study"
				dismissLabel="Dismiss"
				ondismiss={noop}
				queue={{ text: '2 of 5', nextLabel: 'Next', onnext: noop }}
			>
				<p>Ten minutes before bed?</p>
			</Banner>
		</div>
	</section>

	<section data-gallery="LoadState">
		<SectionHeading text="Loaded content and its states" />
		<div class="phone">
			{#each loadStates as [name, r] (name)}
				<SectionHeading text={name} level={3} />
				<LoadState
					resource={r}
					layout="inline"
					level={4}
					empty={{ title: 'No words yet', text: 'Add words while you read.' }}
					off={{ title: 'Words are switched off' }}
				>
					{#snippet children(list)}
						<p class="load-words" lang="zh-Hans">{list.join(' · ')}</p>
					{/snippet}
				</LoadState>
			{/each}
		</div>
	</section>

	<section data-gallery="Sheet">
		<SectionHeading text="Bottom sheet" />
		<div class="frame">
			<Sheet open label="Start a group" title="Start a group">
				<Field label="Name" value="Book club" />
				<Button variant="primary" wide>Start the group</Button>
			</Sheet>
		</div>
	</section>

	<section data-gallery="ConfirmSheet">
		<SectionHeading text="Confirm sheets" />
		<div class="frames">
			<div class="frame">
				<ConfirmSheet
					open
					title="Delete this note?"
					text="It’s gone from every device."
					confirmLabel="Delete"
					onconfirm={noop}
				/>
			</div>
			<div class="frame">
				<ConfirmSheet
					open
					title="Make Jonas choose a new password?"
					text="He’s signed out on every device now."
					confirmLabel="Confirm"
					offer={offerAll}
					note="It’s noted in the activity log."
					onconfirm={noop}
					confirmPasskey={noPasskey}
				/>
			</div>
			<div class="frame">
				<ConfirmSheet
					open
					title="Unlink Google?"
					confirmLabel="Unlink"
					offer={offerPassword}
					error="That password is not right."
					onconfirm={noop}
				/>
			</div>
			<div class="frame">
				<ConfirmSheet
					open
					title="Remove this passkey?"
					confirmLabel="Remove"
					offer={offerProvider}
					providerConfirmed={{ name: 'Google', confirmation: 'c' }}
					onconfirm={noop}
				/>
			</div>
			<div class="frame">
				<ConfirmSheet
					open
					title="Reset two-step sign-in?"
					confirmLabel="Reset"
					offer={offerNone}
					onconfirm={noop}
				/>
			</div>
			<div class="frame">
				<ConfirmSheet
					open
					title="Delete Jonas and their data?"
					confirmLabel="Delete"
					offer={offerPassword}
					canConfirm={false}
					onconfirm={noop}
				>
					<p>3 workspaces, 1,240 cards and 12 books go.</p>
					<Field label="Type jonas to confirm" value="" />
				</ConfirmSheet>
			</div>
		</div>
	</section>

	<section data-gallery="Dialog Drawer Menu">
		<SectionHeading text="Dialog, drawer and menus" />
		<div class="row menus">
			<Menu label="Workspace" text="Chinese" menuLabel="Workspaces" align="start" open>
				<MenuItem checked={true}>Chinese</MenuItem>
				<MenuItem checked={false}>Japanese</MenuItem>
				<MenuItem separator />
				<MenuItem href="#workspaces" icon="settings">Manage workspaces</MenuItem>
			</Menu>
			<Menu label="More actions" icon="more">
				<MenuItem icon="edit">Rename</MenuItem>
			</Menu>
			<Menu label="Workspace: Chinese">
				{#snippet trigger()}<Flag code="zh" size={20} decorative />{/snippet}
				<MenuItem checked={true}>Chinese</MenuItem>
			</Menu>
		</div>
		<div class="frames">
			<div class="frame">
				<Dialog
					open
					title="Delete this deck?"
					description="Its cards and their history are removed. This cannot be undone."
				>
					{#snippet actions()}
						<Button>Keep</Button>
						<Button tone="danger">Delete</Button>
					{/snippet}
				</Dialog>
			</div>
			<div class="frame">
				<Drawer open label="Menu">
					<a href="#home">Home</a>
					<a href="#decks">Decks</a>
				</Drawer>
			</div>
		</div>
	</section>

	<section data-gallery="Stat PitchLines">
		<SectionHeading text="Numbers and pitch lines" />
		<div class="row stats">
			<Stat value="12" label="Day streak" change={{ text: 'Same as last week', direction: 'same' }} />
			<Stat value="1,204" label="Words known" change={{ text: '+38 since last week', direction: 'up' }} />
			<Stat value="87%" label="Recall, last 30 days" change={{ text: '−2 points', direction: 'down' }} />
		</div>
		<div class="grid">
			<PitchLines
				model={pitchModel}
				learner={pitchTake}
				marks={[0.3]}
				label="Your pitch beside the model's: the second syllable falls less"
			/>
			<PitchLines learner={pitchTake} label="Your pitch" />
		</div>
	</section>

	<section data-gallery="PitchAccentLine">
		<SectionHeading text="Pitch-accent lines" />
		<PitchAccentLine readings={accentSamples} credit={false} />
		<PitchAccentLine readings={accentTagged} />
	</section>

	<section data-gallery="RippleMark LotusMark">
		<SectionHeading text="Ripples and the lotus" />
		<div class="phone water-days">
			<p class="caption">The first Home open of the day: each day ripples after its own start</p>
			<div class="days" role="img" aria-label="Last 28 days: studied on 22 days; today is the lotus">
				{#each waterDays as v, i (i)}
					{#if i === waterDays.length - 1}<LotusMark />{:else}<RippleMark
							strength={Math.max(0, v)}
							vacation={v < 0}
							animate
							delay={waterDelays[i]}
						/>{/if}
				{/each}
			</div>
			<p class="caption">Later opens that day, and reduced motion: still</p>
			<div class="days">
				{#each waterDays.slice(-7) as v, i (i)}
					{#if i === 6}<LotusMark label="Today" />{:else}<RippleMark
							strength={Math.max(0, v)}
							vacation={v < 0}
							label={v < 0 ? 'On vacation' : `${Math.round(Math.max(0, v) * 100)} percent of the goal`}
						/>{/if}
				{/each}
			</div>
			<p class="caption">The lotus by the day's progress, and a vacation day (#107)</p>
			<div class="days">
				{#each LOTUS_STAGES as stage (stage)}<LotusMark {stage} size={44} />{/each}
			</div>
			<div class="days">
				{#each LOTUS_STAGES as stage (stage)}<LotusMark {stage} plain />{/each}
			</div>
		</div>
	</section>

	<section data-gallery="KoiField">
		<SectionHeading text="Koi pond" />
		<div class="row ponds">
			<div class="pond"><KoiField seed={7} count={6} height={400} /></div>
			<div class="pond"><KoiField seed={11} count={9} height={400} still /></div>
			<div class="pond accent"><KoiField seed={3} count={3} height={120} tone="on-accent" still /></div>
		</div>
	</section>

	<section data-gallery="DoneCheck ServerRings CourseStream">
		<SectionHeading text="Done check, server rings and the course stream" />
		<div class="row water-small">
			<DoneCheck label="Done" />
			<div class="server">
				<ServerRings size={200} still>
					<span class="logo-dot" role="img" aria-label="qinqin"></span>
				</ServerRings>
			</div>
			<CourseStream points={streamPoints} width={390} height={400} />
		</div>
	</section>

	<section data-gallery="PageHead">
		<SectionHeading text="Page heads" />
		<div class="phone">
			<PageHead title="Cards" back="#study">
				{#snippet actions()}<Button variant="plain" href="#import">Import</Button>{/snippet}
			</PageHead>
			<PageHead title="HSK 3 words" back="#cards" big sub="600 words · 1,580 cards · 31 due now">
				{#snippet actions()}<IconButton icon="download" label="Export this deck" /><IconButton
						icon="filters"
						label="Deck settings"
					/>{/snippet}
			</PageHead>
			<PageHead
				title="At the market"
				back="#course"
				big
				kicker="Unit 4 · lesson 6"
				sub="6 new words · 1 grammar point"
			/>
			<PageHead title="Mei" back="#community" big sub="@mei · friends since March 2026">
				{#snippet lead()}<Face name="Mei" size="xl" />{/snippet}
				{#snippet actions()}<IconButton icon="more" label="More for Mei" />{/snippet}
			</PageHead>
		</div>
	</section>

	<section data-gallery="DeckRow">
		<SectionHeading text="Deck rows" />
		<div class="phone">
			<DeckRow
				name="HSK 3 words"
				href="#deck"
				value="31 due"
				due
				counts={{ new: 120, learning: 90, young: 160, mature: 60, mastered: 40, none: 130 }}
				sub="600 words · 1,580 cards"
			/>
			<DeckRow
				name="Market words"
				href="#deck"
				value="Nothing due"
				counts={{ new: 20, learning: 8, none: 56 }}
				sub="84 words"
			/>
		</div>
	</section>

	<section data-gallery="ActionBar">
		<SectionHeading text="Action bar of a selection" />
		<div class="phone">
			<ActionBar
				label="4 selected"
				actions={[
					{ id: 'move', label: 'Move', icon: 'move', onclick: noop },
					{ id: 'tag', label: 'Tag', icon: 'tag', onclick: noop },
					{ id: 'suspend', label: 'Suspend', icon: 'suspend', onclick: noop },
					{ id: 'reset', label: 'Reset', icon: 'reset', onclick: noop, disabled: true },
					{ id: 'delete', label: 'Delete', icon: 'delete', onclick: noop, danger: true }
				]}
			/>
		</div>
	</section>

	<section data-gallery="StreamStep">
		<SectionHeading text="Steps on the course stream" />
		<div class="row">
			<StreamStep label="Words" state="done" stateLabel="done" href="#words" />
			<StreamStep label="New words" state="current" stateLabel="next" href="#new" />
			<StreamStep label="Grammar: 了" state="open" icon="grammar" stateLabel="open" href="#grammar" />
			<StreamStep label="Reading" state="locked" stateLabel="locked" />
			<StreamStep label="Unit test" state="test" stateLabel="to take" href="#test" />
		</div>
	</section>

	<section data-gallery="ResultHead">
		<SectionHeading text="Head of a result" />
		<div class="phone">
			<ResultHead
				title="Round done"
				line="Tone pairs · 16 of 20 right"
				score={{ value: 16, max: 20, text: '16 of 20 right' }}
			/>
			<ResultHead
				title="Passed · 85 %"
				kicker="Unit 4 test"
				line="17 of 20 right. Unit 5 is open."
				align="start"
			/>
		</div>
	</section>

	<section data-gallery="KeyGrid">
		<SectionHeading text="Grid of keys" />
		<div class="phone">
			<KeyGrid
				label="Consonants"
				value="ㅎ"
				lang="ko"
				options={'ㄱㄴㄷㄹㅁㅂㅅㅇㅈㅊㅋㅌㅍㅎ'.split('').map((j) => ({ value: j, label: j }))}
			/>
		</div>
	</section>

	<section data-gallery="ScreenKeyboard">
		<SectionHeading text="On-screen keyboard" />
		<div class="phone">
			<ScreenKeyboard
				label="Russian keyboard"
				lang="ru"
				target={null}
				rows={['йцукенгшщзхъ', 'фывапролджэ', 'ячсмитьбюё'].map((row) => [...row])}
				alternate={{ label: 'Phonetic', pressed: false, onchange: () => {} }}
			/>
		</div>
	</section>

	<section data-gallery="GradeTrail">
		<SectionHeading text="A card's last reviews" />
		<div class="phone">
			<GradeTrail
				label="Last 12 reviews, oldest first"
				reviews={([1, 3, 3, 1, 2, 3, 1, 3, 4, 1, 3, 3] as const).map((grade, i) => ({
					grade,
					name: `Review ${i + 1}: ${['Again', 'Hard', 'Good', 'Easy'][grade - 1]}`
				}))}
			/>
		</div>
	</section>

	<section data-gallery="ChoiceList">
		<SectionHeading text="Answer choices as a list" />
		<div class="phone">
			<ChoiceList
				label="Before the answer"
				choices={['我把苹果吃了。', '我把吃苹果了。']}
				lang="zh-Hans"
				onpick={noop}
			/>
			<ChoiceList
				label="After a wrong answer"
				choices={['我把苹果吃了。', '我把吃苹果了。', '我吃把苹果了。']}
				answered
				right="我把苹果吃了。"
				picked="我把吃苹果了。"
				lang="zh-Hans"
				onpick={noop}
			/>
		</div>
	</section>

	<section data-gallery="Icon">
		<SectionHeading text="Icons" />
		<div class="row icons">
			{#each icons as name (name)}<span class="icon-cell">
					<Icon {name} size="l" /><small>{name}</small>
				</span>{/each}
		</div>
	</section>
</div>

<style>
	.gallery {
		display: grid;
		gap: var(--space-6);
		padding: var(--space-4);
		background: var(--panel);
		color: var(--text);
		font-family: var(--font-ui);
	}
	section {
		display: grid;
		gap: var(--space-3);
		padding: var(--space-2) 0 var(--space-4);
		background: var(--panel);
	}
	/* The gap and the heading's margin make its 1rem step to the content, as on the pages. */
	section > :global(.section-heading) {
		margin-bottom: var(--space-1);
	}
	/* A phone-wide column (390px boards), so a section's screenshot reads like the boards. */
	.phone {
		display: grid;
		gap: var(--space-2);
		max-width: 24.375rem;
	}
	.phone > :global(.section-heading) {
		margin-bottom: var(--space-2);
	}
	.tiles {
		display: grid;
		grid-template-columns: 1fr 1fr;
		gap: var(--space-3);
	}
	.row {
		display: flex;
		flex-wrap: wrap;
		align-items: center;
		gap: var(--space-3);
	}
	.tall {
		padding-bottom: var(--space-6);
	}
	.menus {
		min-height: 13rem;
		align-items: flex-start;
	}
	.tiles {
		display: grid;
		grid-template-columns: repeat(3, minmax(0, 1fr));
		row-gap: var(--space-4);
		max-width: 24.375rem;
	}
	.icons {
		gap: var(--space-2);
	}
	.icon-cell {
		display: grid;
		justify-items: center;
		gap: var(--space-1);
		width: 4.5rem;
	}
	.icon-cell small {
		font-size: 0.625rem;
		color: var(--readable-muted);
	}
	.grid {
		display: grid;
		grid-template-columns: repeat(auto-fit, minmax(14rem, 1fr));
		gap: var(--space-4);
	}
	.stats {
		gap: var(--space-6);
	}
	.frames {
		display: grid;
		grid-template-columns: repeat(auto-fill, minmax(22rem, 1fr));
		gap: var(--space-4);
	}
	.frame {
		position: relative;
		height: 30rem;
		max-width: 24.375rem;
		overflow: hidden;
		border: 1px dashed var(--hair);
		border-radius: var(--radius);
		transform: translateZ(0);
	}
	.frame :global(dialog) {
		position: absolute;
	}
	.swatches {
		list-style: none;
		padding: 0;
	}
	.swatches li {
		display: inline-flex;
		align-items: center;
		gap: var(--space-2);
	}
	.swatch {
		display: inline-block;
		width: 2.5rem;
		height: 0.75rem;
		border-radius: 3px;
	}
	.caption {
		margin: 0;
		font-size: var(--font-size-xs);
		color: var(--readable-muted);
	}
	.days {
		display: grid;
		grid-template-columns: repeat(7, minmax(0, 1fr));
		gap: 0.625rem;
		justify-items: center;
	}
	.ponds {
		align-items: stretch;
	}
	.pond {
		position: relative;
		isolation: isolate;
		width: 24.375rem;
		height: 25rem;
		border: 1px dashed var(--hair);
	}
	.pond.accent {
		height: 7.5rem;
		background: var(--accent);
	}
	.water-small {
		align-items: center;
		gap: var(--space-6);
	}
	.server {
		display: flex;
		align-items: center;
		justify-content: center;
		width: 15rem;
		height: 15rem;
		overflow: hidden;
	}
	.logo-dot {
		display: block;
		width: 3rem;
		height: 3rem;
		border-radius: 50%;
		background: var(--accent);
	}
	.chart-1 {
		background: var(--chart-1);
	}
	.chart-2 {
		background: var(--chart-2);
	}
	.chart-3 {
		background: var(--chart-3);
	}
	.chart-4 {
		background: var(--chart-4);
	}
	.gallery-para {
		margin: 0;
	}
</style>
