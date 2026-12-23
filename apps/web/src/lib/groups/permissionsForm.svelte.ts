// The load and save state of a permission screen (#319): the server defaults, a group's permissions as the server
// administrator sets them, and a group admin's narrowing. One place for the order of the server's answers (#369,
// #446):
//   - every load and every save takes a ticket; a load starts a new scope (the screen's group). A load's answer is
//     shown only if no later load or save has answered since; a save's answer only if no load started after it (the
//     group changed) — an older answer that arrives late never replaces a newer one;
//   - while a save is out, its control shows the value being saved (`shown`), and after the answer what the server
//     stored: a refused save puts the control back instead of leaving it showing a value that was never stored;
//   - "Saved." stays until the next save answers (it is never blanked at a save's start) and goes on a refusal.
//
// API: const form = new PermissionsForm<Answer, Value>()
//   form.load(() => api.get(id))            in the screen's $effect on the group id
//   form.save(() => api.put(id, change), { key, value }?)
//   form.shown(key, stored)                 the value a control shows
//   form.data / error / notice / busy        what the screen renders
import { errorText } from '#lib/api/apiErrors.ts';
import { t } from '#lib/i18n/index.ts';

/** The load and save state of a permission screen (#319): only the newest answer of a scope applies. */
export class PermissionsForm<T, V = unknown> {
	data = $state.raw<T | null>(null);
	error = $state('');
	notice = $state('');
	busy = $state(false);
	/** The change a save is sending: what its control shows until the answer. */
	pending = $state.raw<{ key: string; value: V } | null>(null);

	#ticket = 0;
	/** The ticket of the newest load: its scope (the group shown). */
	#scope = 0;
	/** The ticket of the newest answer applied. */
	#applied = 0;

	/** shown is the value the control of `key` shows: the one being saved, else the stored one. */
	shown<S extends V>(key: string, stored: S): V {
		const p = this.pending;
		return p !== null && p.key === key ? p.value : stored;
	}

	load(run: () => Promise<T>): void {
		const at = ++this.#ticket;
		this.#scope = at;
		this.pending = null;
		this.notice = '';
		this.error = '';
		run().then(
			(d) => {
				if (at !== this.#scope || at < this.#applied) return;
				this.#applied = at;
				this.data = d;
			},
			(err) => {
				if (at !== this.#scope || at < this.#applied) return;
				this.error = errorText(err, t('groups.permissions.loadFailed'));
			}
		);
	}

	async save(run: () => Promise<T>, pending?: { key: string; value: V }): Promise<void> {
		if (this.busy) return;
		const at = ++this.#ticket;
		this.busy = true;
		this.pending = pending ?? null;
		this.error = '';
		try {
			const d = await run();
			if (at < this.#scope || at < this.#applied) return;
			this.#applied = at;
			this.data = d;
			this.notice = t('groups.permissions.saved');
		} catch (err) {
			if (at < this.#scope) return;
			this.notice = '';
			this.error = errorText(err, t('groups.permissions.saveFailed'));
		} finally {
			this.busy = false;
			if (at >= this.#scope) this.pending = null;
		}
	}
}
