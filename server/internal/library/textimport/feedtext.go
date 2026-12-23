package textimport

// FromHTML reads the HTML of a feed item's own text (an RSS
// content:encoded or an Atom content) as a fetched page is read: chrome
// is pruned, the text becomes chapters, and the language and title rules
// of an import apply. title is the item's title; the caller sets the
// source.
func FromHTML(fragment, title, workspaceLanguage string) (Result, error) {
	if len(fragment) > MaxBytes {
		return Result{}, ErrTooLarge
	}
	_, chs, err := article([]byte(fragment), "text/html; charset=utf-8")
	if err != nil {
		return Result{}, err
	}
	res := Result{Format: FormatHTML, Encoding: "UTF-8", Chapters: chs}
	if res.Detected, err = detectLanguage(allText(chs), workspaceLanguage); err != nil {
		return Result{}, err
	}
	res.Language = workspaceLanguage
	if res.Detected != "" {
		res.Language = res.Detected
	}
	res.Title = chooseTitle(title, KindURL, "", "", chs, false)
	return res, nil
}
