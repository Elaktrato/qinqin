-- Your themes (#311, docs/contracts/themes/README.md "Your themes"): a learner's own colour themes, made in the
-- theme editor. One row per theme of one user; `data` is the theme in the canonical theme-file form
-- (themes.Theme.MarshalJSON), validated on every write; `theme_id` starts with own- (uploaded packs may not use the
-- prefix). Private to the user: deleted with the account, in the personal backup (account.json `ownThemes`),
-- replaced on a restore. At most 32 per user (the store enforces it).
CREATE TABLE user_themes (
    user_id INTEGER NOT NULL REFERENCES users(id),
    theme_id TEXT NOT NULL CHECK (length(theme_id) BETWEEN 5 AND 64 AND substr(theme_id, 1, 4) = 'own-'),
    data TEXT NOT NULL CHECK (json_valid(data) AND json_type(data) = 'object'),
    created_at TEXT NOT NULL,
    updated_at TEXT NOT NULL,
    PRIMARY KEY (user_id, theme_id)
);
