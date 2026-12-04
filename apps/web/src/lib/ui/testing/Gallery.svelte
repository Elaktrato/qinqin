<script lang="ts">
	// The component gallery (#98): every base component in its variants and
	// states, for the gallery test and the screenshots. It lives in testing/
	// and no route imports it, so it never ships (notShipped.test.ts).
	// Floating layers render open by prop inside a transformed frame, which
	// becomes the containing block of their fixed position.
	import Button from '../Button.svelte';
	import Chip from '../Chip.svelte';
	import Tag from '../Tag.svelte';
	import Dialog from '../Dialog.svelte';
	import Drawer from '../Drawer.svelte';
	import Field from '../Field.svelte';
	import Flag from '$lib/components/Flag.svelte';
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
	import Tooltip from '../Tooltip.svelte';
	import { LUCIDE_NAMES, type IconName } from '../icons/lucide';
	import PitchLines from '$lib/speaking/PitchLines.svelte';
	import { STAGE_INFO } from '$lib/stages/stages';

	const icons = Object.keys(LUCIDE_NAMES) as IconName[];
	// Speaking (#213): a model saying a 2nd then a 4th tone, and a take whose 4th tone falls too little, with a gap
	// where the voice stops between the syllables.
	const pitchTimes = Array.from({ length: 60 }, (_, i) => i * 0.01);
	const pitchModel = pitchTimes.map((t) => ({ time: t, st: t < 0.27 ? -3 + (t / 0.27) * 7 : t < 0.33 ? null : 5 - ((t - 0.33) / 0.27) * 9 }));
	const pitchTake = pitchTimes.map((t) => ({ time: t, st: t < 0.25 ? -2 + (t / 0.25) * 5 : t < 0.34 ? null : 3 - ((t - 0.34) / 0.26) * 3 }));
	const tabs = [
		{ id: 'overview', label: 'Overview' },
		{ id: 'characters', label: 'Characters' },
		{ id: 'week', label: 'Week' }
	];
	let word = $state('学习');
	let grouping = $state('level');
	const groupings = [
		{ value: 'level', label: 'HSK level' },
		{ value: 'grade', label: 'Grade' },
		{ value: 'frequency', label: 'Frequency' }
	];
</script>

<div class="gallery">
	<section data-gallery="Icon">
		<h2>Icons</h2>
		<div class="row icons">
			{#each icons as name (name)}<span class="icon-cell"><Icon {name} size="l" /><small>{name}</small></span>{/each}
		</div>
	</section>

	<section data-gallery="Button">
		<h2>Buttons</h2>
		<div class="row">
			<Button variant="primary">Show answer</Button>
			<Button>Edit</Button>
			<Button variant="plain">Skip</Button>
			<Button variant="filled">Sign in</Button>
			<Button tone="danger">Delete deck</Button>
			<Button variant="plain" tone="danger">Remove</Button>
			<Button icon="add">Add to deck</Button>
			<Button disabled>Disabled</Button>
			<Button busy variant="primary">Saving</Button>
		</div>
	</section>

	<section data-gallery="IconButton">
		<h2>Icon buttons and a tooltip</h2>
		<div class="row tall">
			<IconButton label="Search" icon="search" />
			<IconButton label="Play pronunciation" icon="sound" />
			<IconButton label="Bookmark" icon="bookmark" pressed />
			<IconButton label="Delete" icon="delete" disabled />
			<Tooltip text="Home" open>
				{#snippet children()}<IconButton label="Home (tooltip open)" icon="home" tooltip={false} />{/snippet}
			</Tooltip>
		</div>
	</section>

	<section data-gallery="Field">
		<h2>Fields</h2>
		<div class="grid">
			<Field label="Search" type="search" hideLabel placeholder="Search words, readings, meanings" />
			<Field label="Type the word" bind:value={word} hint="Pinyin with tone numbers works too" />
			<Field label="Email" value="mei@" error="Not an email address" />
			<Field label="Note" multiline value="A note about this word." />
		</div>
	</section>

	<section data-gallery="Select">
		<h2>Selects</h2>
		<div class="grid">
			<Select label="Group by" bind:value={grouping} options={groupings} />
			<Select label="Stage" value="all" options={[{ value: 'all', label: 'All' }]} hint="One choice at a time" />
			<Select label="Sort" value="a" options={[{ value: 'a', label: 'A' }]} error="Choose a sort order" />
			<Select label="Disabled" value="a" options={[{ value: 'a', label: 'A' }]} disabled />
		</div>
	</section>

	<section data-gallery="Tabs">
		<h2>Tabs</h2>
		<Tabs label="Stats views" {tabs} selected="overview">
			{#snippet panel(id)}<p>Panel: {id}</p>{/snippet}
		</Tabs>
		<Tabs label="Stats pages" tabs={tabs.map((t) => ({ ...t, href: `#${t.id}` }))} selected="week" />
	</section>

	<section data-gallery="Menu">
		<h2>Menus</h2>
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
			<!-- Custom triggers (#99): the frame's flag and avatar. -->
			<Menu label="Workspace: Chinese">
				{#snippet trigger()}<Flag code="zh" size={20} decorative />{/snippet}
				<MenuItem checked={true}>Chinese</MenuItem>
			</Menu>
			<Menu label="Account menu">
				{#snippet trigger()}<span class="avatar" aria-hidden="true">U</span>{/snippet}
				<MenuItem keepOpen icon="palette">Theme</MenuItem>
			</Menu>
		</div>
	</section>

	<section data-gallery="Chip">
		<h2>Chips</h2>
		<div class="row">
			<Chip>HSK 1</Chip>
			<Chip tone="accent">Top 500</Chip>
			<Chip tone="good">In 2 decks</Chip>
		</div>
	</section>

	<section data-gallery="Tag">
		<h2>Tags</h2>
		<div class="row">
			<Tag>new</Tag>
			<Tag>Again, look 2 of 3</Tag>
			<Tag>General</Tag>
			<Tag tone="accent">≈ HSK 2</Tag>
		</div>
	</section>

	<section data-gallery="Banner">
		<h2>Banners</h2>
		<Banner heading="New course" dismissLabel="Dismiss" ondismiss={() => {}}><p>HSK 3 starts in January.</p></Banner>
		<Banner tone="important" heading="Maintenance on Sunday"><p>The server is down from 8 to 9 am.</p></Banner>
	</section>

	<section data-gallery="PitchLines">
		<h2>Pitch lines</h2>
		<div class="grid">
			<PitchLines model={pitchModel} learner={pitchTake} marks={[0.3]} label="Your pitch beside the model's: the second syllable falls less" />
			<PitchLines learner={pitchTake} label="Your pitch" />
		</div>
	</section>

	<section data-gallery="Tokens">
		<h2>Stage scale and chart series</h2>
		<!-- The colour tokens #354 adds (docs/contracts/themes/README.md, Derived tokens): the study stages of
		     lib/stages with their names, and the four chart series. -->
		<ul class="row swatches" aria-label="Stages">
			{#each STAGE_INFO as item (item.stage)}
				<li><span class="swatch st-{item.stage}" aria-hidden="true"></span>{item.label}</li>
			{/each}
		</ul>
		<ul class="row swatches" aria-label="Chart series">
			{#each [1, 2, 3, 4] as n (n)}
				<li><span class="swatch chart-{n}" aria-hidden="true"></span>Series {n}</li>
			{/each}
		</ul>
	</section>

	<section data-gallery="Stat">
		<h2>Numbers</h2>
		<div class="row stats">
			<Stat value="12" label="Day streak" change={{ text: 'Same as last week', direction: 'same' }} />
			<Stat value="1,204" label="Words known" change={{ text: '+38 since last week', direction: 'up' }} />
			<Stat value="87%" label="Recall, last 30 days" change={{ text: '−2 points', direction: 'down' }} />
			<Stat value="9 h" label="Studied this month" />
		</div>
	</section>

	<section data-gallery="Section Panel">
		<h2>Sections and a panel</h2>
		<Panel>
			<Section title="Meanings" level={3}>
				<p>to study; to learn</p>
			</Section>
			<Section title="Characters" level={3}>
				{#snippet actions()}<IconButton label="Edit characters" icon="edit" size="s" />{/snippet}
				<p>学 习</p>
			</Section>
		</Panel>
		<Panel raised><p>A raised inset.</p></Panel>
	</section>

	<section data-gallery="Dialog">
		<h2>Dialog</h2>
		<div class="frame">
			<Dialog open title="Delete this deck?" description="Its cards and their history are removed. This cannot be undone.">
				{#snippet actions()}
					<Button>Keep</Button>
					<Button tone="danger">Delete</Button>
				{/snippet}
			</Dialog>
		</div>
	</section>

	<section data-gallery="Drawer">
		<h2>Drawer</h2>
		<div class="frame">
			<Drawer open label="Menu">
				<a href="#home">Home</a>
				<a href="#decks">Decks</a>
			</Drawer>
		</div>
	</section>

	<section data-gallery="Sheet">
		<h2>Sheet</h2>
		<div class="frame">
			<Sheet open label="学习">
				<p class="term">学习 <Chip>HSK 1</Chip></p>
				<p>xuéxí — to study; to learn</p>
				<div class="row"><Button variant="primary" icon="add">Add to deck</Button><Button>I know this</Button></div>
			</Sheet>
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
	h2 {
		margin: 0 0 var(--space-3);
		font-size: var(--font-size-label);
		font-weight: var(--weight-medium);
		color: var(--readable-muted);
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
	.avatar {
		display: inline-grid;
		place-items: center;
		width: 1.75rem;
		height: 1.75rem;
		border-radius: 50%;
		background: var(--raised);
		font-weight: var(--weight-strong);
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
	.frame {
		position: relative;
		height: 22rem;
		overflow: hidden;
		border: 1px dashed var(--hair);
		border-radius: var(--radius);
		transform: translateZ(0);
	}
	.frame :global(dialog) {
		position: absolute;
	}
	.term {
		font-size: var(--font-size-xl);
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
	.st-none {
		box-sizing: border-box;
		border: 1px solid var(--stage-none);
	}
	.st-new {
		background: var(--stage-new);
	}
	.st-learning {
		background: var(--stage-learning);
	}
	.st-young {
		background: var(--stage-young);
	}
	.st-mature {
		background: var(--stage-mature);
	}
	.st-mastered {
		background: var(--stage-mastered);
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
</style>
