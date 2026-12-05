import { describe, expect, it } from 'vitest';
import { backupError, includeBody, PARTS, restoreSteps } from './serverBackupView';

describe('serverBackupView', () => {
	it('builds the include list in a fixed order', () => {
		expect(includeBody(new Set(['audio', 'db']))).toEqual(['db', 'audio']);
		expect(includeBody(new Set(PARTS.map((p) => p.id)))).toEqual(['db', 'books', 'packs', 'audio']);
	});
	it('words the errors and lists the restore steps', () => {
		expect(backupError('insufficient_storage', 'x')).toContain('free space');
		expect(backupError('backup_running', 'x')).toBe('A backup is already running.');
		expect(backupError('zzz', 'fallback')).toBe('fallback');
		expect(restoreSteps().join(' ')).toContain('QINQIN_SECRET');
	});
});
