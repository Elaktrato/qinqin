// The card browser's search field and the address (#305): the field shows
// what is typed until the address changes on its own (Back, Forward, a
// saved filter), then it shows the address's text. Pure.

/**
 * searchTextAfter: the field's text once the address carries `urlQ`; `sentQ`
 * is the text the page itself last wrote to the address, `current` the field's.
 */
export function searchTextAfter(urlQ: string, sentQ: string, current: string): string {
	return urlQ === sentQ ? current : urlQ;
}
