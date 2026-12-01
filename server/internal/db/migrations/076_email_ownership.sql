-- An address belongs to the account that proved it (#325, docs/contracts/auth/
-- README.md "Email addresses"). Until now every stored address was unique, so
-- registration and an email change answered email_taken and told anyone
-- whether an address had an account. Now only verified addresses are unique:
-- an unverified one is stored without a check, and the conflict surfaces when
-- the code from the mailbox is entered, that is to the owner of the mailbox.
-- Every existing address stays (the old index was stricter); lookups by
-- address keep an index.
DROP INDEX idx_users_email_norm;
CREATE UNIQUE INDEX idx_users_email_verified ON users (email_norm)
    WHERE email_norm IS NOT NULL AND email_verified_at IS NOT NULL;
CREATE INDEX idx_users_email_norm ON users (email_norm) WHERE email_norm IS NOT NULL;
