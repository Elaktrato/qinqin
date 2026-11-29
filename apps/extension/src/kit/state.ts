// `$app/state` in the add-on's pages: a page that never navigates.
export const page = {
	get url(): URL {
		return new URL(window.location.href);
	},
	params: {} as Record<string, string>,
	route: { id: null as string | null },
	status: 200,
	error: null,
	data: {} as Record<string, unknown>,
	state: {} as Record<string, unknown>,
	form: null
};
