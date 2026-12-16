-- #343: sign-in with GitHub, Discord and X. These providers speak OAuth 2.0
-- without OpenID Connect, so a provider row says which protocol it uses.
--
-- oidc_providers.kind: 'oidc' (discovery and an ID token, as before) or one
-- of the built-in OAuth adapters 'github', 'discord', 'x' (fixed endpoints;
-- the identity comes from the provider's user API, the access token is
-- revoked right after). For an adapter the issuer column holds the
-- provider's fixed address (https://github.com, https://discord.com,
-- https://x.com): a subject stays unique per issuer, and the issuer still
-- never changes. Additive: every existing row is 'oidc'.
ALTER TABLE oidc_providers ADD COLUMN kind TEXT NOT NULL DEFAULT 'oidc'
    CHECK (kind IN ('oidc', 'github', 'discord', 'x'));
