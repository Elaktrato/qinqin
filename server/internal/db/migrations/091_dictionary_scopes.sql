-- Dictionary scopes (#318, docs/contracts/yomitan/README.md "Scopes").
--
-- A dictionary is installed for everyone (scope 'server', every row before
-- this migration), for the members of a group ('group', owner_group_id) or
-- for one user ('personal', owner_user_id). A group or personal dictionary
-- is a local pack (local = 1): never in a data package, nothing for an
-- anonymous caller, and seen only by its scope (pack.LocalCondition). The
-- frequency pack a Yomitan file makes carries the same scope.
-- installed_by: who uploaded a group or personal dictionary (its bytes count
-- towards their storage quota); cleared when that account is deleted.
-- bytes: the size of the uploaded file.
ALTER TABLE dictionaries ADD COLUMN scope TEXT NOT NULL DEFAULT 'server' CHECK (scope IN ('server', 'group', 'personal'));
ALTER TABLE dictionaries ADD COLUMN owner_user_id INTEGER REFERENCES users (id);
ALTER TABLE dictionaries ADD COLUMN owner_group_id INTEGER REFERENCES user_groups (id);
ALTER TABLE dictionaries ADD COLUMN installed_by INTEGER REFERENCES users (id);
ALTER TABLE dictionaries ADD COLUMN bytes INTEGER NOT NULL DEFAULT 0;
ALTER TABLE frequency_packs ADD COLUMN scope TEXT NOT NULL DEFAULT 'server' CHECK (scope IN ('server', 'group', 'personal'));
ALTER TABLE frequency_packs ADD COLUMN owner_user_id INTEGER REFERENCES users (id);
ALTER TABLE frequency_packs ADD COLUMN owner_group_id INTEGER REFERENCES user_groups (id);
