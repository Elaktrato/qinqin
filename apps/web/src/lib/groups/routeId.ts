// The group id in a /groups/<id>/… address (#364): a positive safe integer, else null (the page shows "not found").
export function groupIdOf(raw: string | undefined): number | null {
	if (!raw || !/^\d+$/.test(raw)) return null;
	const id = Number(raw);
	return Number.isSafeInteger(id) && id > 0 ? id : null;
}
