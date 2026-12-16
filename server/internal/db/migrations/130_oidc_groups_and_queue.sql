-- #379: provider sign-ups through the approval queue, and a provider's
-- groups claim mapped to qinqin groups and the admin role
-- (docs/contracts/auth/oidc.json, docs/contracts/auth/registrations.json).
--
-- oidc_providers.groups_claim: the ID token claim that lists the person's
-- groups at the provider ('' = not read). Only the values listed in
-- oidc_group_rules do anything: a rule maps one exact value to one qinqin
-- group (group_id) or to the server admin role (admin = 1), never both. A
-- value with no rule, whatever its name, grants nothing (the allow-list).
-- The rules apply when an account is made through the provider. Server
-- data: in the server backup, never in an export. A provider's rules go
-- with it; a group's rules go with the group (groups/delete.go).
--
-- registration_requests: a sign-up through a provider in the approval
-- mode waits like a password one. oidc_provider_id and oidc_subject name
-- the provider account the approved account is linked to (hash is '': it
-- has no password); oidc_email is what the provider showed, kept for the
-- link (display only). oidc_groups: the JSON array of the group ids its
-- groups claim mapped to, pre-selected on approval (ids of deleted groups
-- are skipped when read). oidc_admin: the claim mapped to the admin role;
-- shown to the approving administrator, never applied by an approval.
-- One waiting request per provider account.

ALTER TABLE oidc_providers ADD COLUMN groups_claim TEXT NOT NULL DEFAULT '' CHECK (length(groups_claim) <= 64);

CREATE TABLE oidc_group_rules (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    provider_id INTEGER NOT NULL REFERENCES oidc_providers(id),
    value TEXT NOT NULL CHECK (length(value) BETWEEN 1 AND 256),
    group_id INTEGER REFERENCES user_groups(id),
    admin INTEGER NOT NULL DEFAULT 0 CHECK (admin IN (0, 1)),
    CHECK ((group_id IS NULL) = (admin = 1))
);
CREATE INDEX oidc_group_rules_provider ON oidc_group_rules (provider_id, id);
CREATE INDEX oidc_group_rules_group ON oidc_group_rules (group_id);

ALTER TABLE registration_requests ADD COLUMN oidc_provider_id INTEGER REFERENCES oidc_providers(id);
ALTER TABLE registration_requests ADD COLUMN oidc_subject TEXT CHECK (oidc_subject IS NULL OR length(oidc_subject) BETWEEN 1 AND 255);
ALTER TABLE registration_requests ADD COLUMN oidc_email TEXT CHECK (oidc_email IS NULL OR length(oidc_email) <= 320);
ALTER TABLE registration_requests ADD COLUMN oidc_groups TEXT NOT NULL DEFAULT '[]';
ALTER TABLE registration_requests ADD COLUMN oidc_admin INTEGER NOT NULL DEFAULT 0 CHECK (oidc_admin IN (0, 1));
CREATE UNIQUE INDEX registration_requests_oidc ON registration_requests (oidc_provider_id, oidc_subject)
    WHERE oidc_provider_id IS NOT NULL;
