// Loaded by app.html as a classic, blocking script in <head>: the content security policy allows no inline
// script (docs/contracts/headers/README.md).
// First paint of the reading settings (#234, lib/theme/reading.ts, applyReading): the sizes, spacing and
// Latin font this device painted last, before the app loads. Exactly the values readingVars makes; anything
// else applies nothing (reading.dom.test.ts runs both and compares).
(function () {
	try {
		var P = [
			['--ui-scale', /^(1|1\.15|1\.3|1\.5)$/],
			['--study-scale', /^(1|1\.25|1\.5|1\.75|2)$/],
			['--line-scale', /^(1|1\.2|1\.4)$/],
			['--reading-letter-spacing', /^(0|0\.06|0\.12)em$/],
			['--reading-word-spacing', /^(0|0\.08|0\.16)em$/],
			['--body-line', /^(1\.5|1\.8)$/],
			['--font-ui', /^[A-Za-z0-9 ,"'-]{1,300}$/]
		];
		var v = JSON.parse(localStorage.getItem('qinqin.reading.last.v1') || 'null');
		var ok = v && typeof v === 'object' && !Array.isArray(v) && Object.keys(v).length === P.length;
		for (var i = 0; ok && i < P.length; i++) {
			var x = v[P[i][0]];
			ok =
				((P[i][0] === '--font-ui' || P[i][0] === '--body-line') && x === null) ||
				(typeof x === 'string' && P[i][1].test(x));
		}
		if (!ok) return;
		var root = document.documentElement;
		for (var j = 0; j < P.length; j++) {
			if (v[P[j][0]] === null) root.style.removeProperty(P[j][0]);
			else root.style.setProperty(P[j][0], v[P[j][0]]);
		}
	} catch {
		// Storage blocked or a corrupt value: the app applies the settings once the row loads.
	}
})();
