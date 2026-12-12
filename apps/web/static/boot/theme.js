// Loaded by app.html as a classic, blocking script in <head>: the content security policy allows no inline
// script (docs/contracts/headers/README.md).
// First paint (lib/theme/apply.ts, applyLastTokens): the tokens this
// device painted last, before the app loads. No colour of its own;
// nothing stored or anything malformed paints nothing. NAMES is
// lib/theme/derive.ts TOKEN_NAMES (apply.dom.test.ts compares them);
// the stored names must be exactly these, as loadLastTokens wants.
(function () {
	try {
		var NAMES = [
			'--chrome',
			'--panel',
			'--raised',
			'--line',
			'--text',
			'--muted',
			'--good',
			'--warn',
			'--bad',
			'--grade-again',
			'--grade-hard',
			'--grade-good',
			'--grade-easy',
			'--accent',
			'--on-accent',
			'--hair',
			'--reading-accent',
			'--readable-bad',
			'--readable-muted',
			'--readable-grade-again',
			'--readable-grade-hard',
			'--readable-grade-good',
			'--readable-grade-easy',
			'--focus-colour',
			'--float-edge',
			'--accent-14',
			'--accent-32',
			'--accent-58',
			'--accent-100',
			'--primary-wash',
			'--selected-wash',
			'--highlight-wash',
			'--highlight-yellow',
			'--highlight-green',
			'--highlight-blue',
			'--highlight-pink',
			'--stage-none',
			'--stage-new',
			'--stage-learning',
			'--stage-young',
			'--stage-mature',
			'--stage-mastered',
			'--chart-1',
			'--chart-2',
			'--chart-3',
			'--chart-4'
		];
		var last = JSON.parse(localStorage.getItem('qinqin.theme.last.v1') || 'null');
		var dark =
			last &&
			(last.mode === 'dark' || (last.mode === 'system' && matchMedia('(prefers-color-scheme: dark)').matches));
		var slot = last && last.v === 1 && (dark ? last.dark : last.light);
		var ok =
			slot &&
			(slot.scheme === 'light' || slot.scheme === 'dark') &&
			slot.vars &&
			/^(4|10|16)px$/.test(last.radius) &&
			/^(0\.75|1)$/.test(last.space);
		ok = ok && Object.keys(slot.vars).length === NAMES.length;
		var names = ok ? NAMES : [];
		for (var i = 0; ok && i < names.length; i++) {
			ok = typeof slot.vars[names[i]] === 'string' && /^#[0-9a-f]{6}([0-9a-f]{2})?$/.test(slot.vars[names[i]]);
		}
		if (ok && names.length > 0) {
			var root = document.documentElement;
			for (var j = 0; j < names.length; j++) root.style.setProperty(names[j], slot.vars[names[j]]);
			root.style.setProperty('--radius', last.radius);
			root.style.setProperty('--space', last.space);
			root.style.colorScheme = slot.scheme;
			root.dataset.scheme = slot.scheme;
			var meta = document.querySelector('meta[name="theme-color"]');
			if (meta && slot.vars['--chrome']) meta.setAttribute('content', slot.vars['--chrome']);
		}
	} catch {
		// Storage blocked or a corrupt value: the app paints the fallback.
	}
})();
