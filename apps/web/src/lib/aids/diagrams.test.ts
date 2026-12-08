import { describe, expect, it } from 'vitest';

import fixture from '../../../../../docs/contracts/aids/diagrams.json';
import { ratio } from '#lib/theme/contrast.ts';
import { FALLBACK_THEMES } from '#lib/theme/fallback.ts';
import {
	DIAGRAM_ROLES,
	MAX_PARTS,
	MAX_PART_LENGTH,
	ROLE_STYLES,
	convertDiagram,
	diagramOf,
	diagramText,
	roleColors,
	type DiagramPart
} from './diagrams';

describe('aids/diagrams contract (#276)', () => {
	it('pins the roles, their hues and lines, and the limits', () => {
		expect(fixture.rule).toBe('aids/diagrams');
		expect([...DIAGRAM_ROLES]).toEqual(fixture.roles.map((r) => r.role));
		expect(DIAGRAM_ROLES.map((role) => ({ role, ...ROLE_STYLES[role] }))).toEqual(fixture.roles);
		expect(MAX_PARTS).toBe(fixture.maxParts);
		expect(MAX_PART_LENGTH).toBe(fixture.maxPartLength);
	});

	for (const c of fixture.validate) {
		it(`validate: ${c.name}`, () => {
			const got = diagramOf(c.text, c.diagram as DiagramPart[] | null);
			if (c.diagram === null) expect(got).toBeNull();
			else if (c.valid) expect(got).toEqual(c.diagram);
			else expect(got).toBeNull();
		});
	}

	for (const c of fixture.convert) {
		it(`convert: ${c.name}`, () => {
			expect(convertDiagram(c.diagram as DiagramPart[], () => c.converted)).toEqual(c.expect);
		});
	}

	for (const c of fixture.text) {
		it(`text: ${c.name}`, () => {
			expect(diagramText(c.diagram as DiagramPart[], (role) => role)).toBe(c.expect);
		});
	}

	for (const c of fixture.colors) {
		it(`colours on ${c.colors.panel}/${c.colors.text}`, () => {
			expect(roleColors(c.colors)).toEqual(c.expect);
		});
	}
});

describe('role colours in the bundled themes', () => {
	for (const theme of FALLBACK_THEMES) {
		it(`${theme.id}: the text reads on every block, every edge on the panel`, () => {
			const colors = roleColors(theme.colors);
			for (const role of DIAGRAM_ROLES) {
				if (ratio(theme.colors.text, theme.colors.panel) >= fixture.tint.minText) {
					expect(ratio(theme.colors.text, colors[role].bg)).toBeGreaterThanOrEqual(fixture.tint.minText);
				}
				expect(ratio(colors[role].edge, theme.colors.panel)).toBeGreaterThanOrEqual(fixture.tint.minEdge);
			}
		});
	}
});

describe('diagramOf beyond the fixture', () => {
	it('is null without a diagram', () => {
		expect(diagramOf('他是学生。', undefined)).toBeNull();
	});
	it('is null for a value that is not a list of parts', () => {
		expect(diagramOf('他', [{ text: 1, role: 'subject' }] as unknown as DiagramPart[])).toBeNull();
	});
});
