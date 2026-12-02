-- The password policy (#316, docs/contracts/auth/password-policy.json): the
-- adjustable part lives in the one auth_settings row. The minimum length
-- starts at the owner's floor of 12 (an administrator may raise it up to 128,
-- never lower it; the server checks); 0 days means passwords never expire.
-- Existing passwords are not checked: the policy applies to the next new one.
ALTER TABLE auth_settings ADD COLUMN password_min_length INTEGER NOT NULL DEFAULT 12
    CHECK (password_min_length BETWEEN 12 AND 128);
ALTER TABLE auth_settings ADD COLUMN password_max_age_days INTEGER NOT NULL DEFAULT 0
    CHECK (password_max_age_days BETWEEN 0 AND 3650);
