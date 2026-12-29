# Accounts and sign-in

This page is the user's side: signing in, sessions, two-step sign-in and your password. Registration modes, invites, account management and the mail setup are for administrators: see [Accounts, registration and invites](Admin-users-and-registration) and [Email, two-step sign-in and security](Admin-email-and-security).

## Signing in

The sign-in page asks for your **Username** and password. Depending on the server it also offers:

- **Forgot password?** where the server has email: enter your username or the email address of your account, and if it has a verified address a reset link is mailed to it; the link works for one hour. Without email the page says "Forgot your password? Ask your administrator for a reset link." A link from an administrator works for 24 hours by default.
- **Email me a code**, where the administrator turned sign-in by emailed code on (see Two-step sign-in below).
- **Use a passkey** (see Passkeys below).
- **Create an account** (a link to registration) when registration is open, or a note about invite links.
- Links to the server's **Terms of use**, **Privacy policy** and **Imprint**, where the administrator published them (Server admin → Branding). The same links are in the account menu. A server can also show its own name and logo on the sign-in screens.

Usernames are matched exactly at sign-in; for new names, `Bob`, `bob` and a fullwidth `Ｂob` count as the same name ([Getting started](Getting-started#signing-in)). A disabled account gets "This account is disabled. Ask an administrator to enable it." with the right password, and the usual refusal with a wrong one.

On a new server the administrator signs in as `admin` (or the name the server owner chose) with the one-time password from the server's log ([Deploying](Admin-deploying#the-bootstrap-administrator)) and must choose a new password first. If an administrator gave you a temporary password, or the server requires two-step sign-in and you have no second step yet, your first page is **Choose a new password** or **Two-step sign-in is required**. Until you have done that, only that page, the Sources page and **Sign out instead** are open.

## Linked accounts (sign-in services)

When the administrator has set up a sign-in service (your school's or company's login, Google, Microsoft, GitHub,
Discord or X), the sign-in page shows **Continue with …** under "Or sign in with another account".

- **Link it** in Settings → Profile and sign-in → Ways to sign in → **Linked accounts** (**Link**, then your password): you go to the service, sign
  in there and come back linked. Afterwards **Continue with …** signs you in. If you have an authenticator or a
  passkey, qinqin still asks for it, unless the administrator trusts the service's own two-step sign-in.
- **A new account** through the service is possible only where the administrator allows it (and with an invite link
  on an invite-only server). Where new accounts need an administrator's approval, a sign-up through the service waits
  in the same queue as one with a password ("Waiting for approval"); once approved, you sign in with the service. Such
  an account has no password: set one under Linked accounts (**Set a password**,
  confirmed by signing in at the service again).
- **Unlink** a service under Linked accounts. Your last way to sign in (a password, a passkey or a linked account)
  cannot be removed.
- Signing in with a service never connects to an existing qinqin account just because the email address matches.
- Finish a sign-in in the same browser tab you started it in. The Android app does not offer these sign-ins yet.

## Terms of use

An administrator can ask everyone to accept the server's terms of use. When you create an account you tick **I accept
the terms of use** (with a link to **Read** them). If you are already signed in, the app shows the terms and **Accept
and continue** before anything else, and again each time the administrator publishes a new version of the terms. If
you do not want to accept, **Sign out instead**, or **I don't accept: download my data or delete my account** lets you
take [your data](Your-data) with you and delete the account. Until you accept, your [access tokens](API-Access-tokens)
do not work either. You read the terms, the privacy policy and the imprint in your interface language where the
administrator wrote them in it, otherwise in English ([Branding and legal pages](Admin-users-and-registration#branding-and-legal-pages-server-admin--branding)).

## Sessions

Signing in gives your browser a random token (64 hex characters). The server stores only a hash of it, so a copy of the database or a backup hands out no live session. A session you have not used for 90 days stops working, and every session ends a year after you signed in, so you sign in again at least once a year. **Sign out** ends the session on the server too, and the app forgets everything it kept in memory for you (cards, decks, entries, audio, the journal, offline copies), so the next person who signs in on the same device sees none of it. The same happens when a session expires or another tab signs in as someone else; only an explicit sign-out also forgets the chosen workspace.

Settings → Profile and sign-in → Signed in on lists your signed-in devices with a coarse label such as "Firefox on Linux" (never the raw User-Agent, never an address), when each signed in and when it was last active. You can end one (**Sign out**), **Sign out everywhere else**, or **Sign out everywhere**.

If a session ends (it expired, you revoked it elsewhere, or an administrator signed you out), the app returns you to sign-in. Reviews you made offline stay queued for your account and are sent after you sign in again ([Install as an app and study offline](Install-and-offline)).

## Two-step sign-in

- **Authenticator app** (TOTP: 6 digits, 30 seconds). Add it in Settings → Profile and sign-in → Two-step sign-in (**Set up two-step sign-in**). You scan a QR code (drawn in your browser; the secret is never sent anywhere else) or type the secret, confirm with a code, and receive **10 single-use recovery codes** (copy them or **Download .txt**, then tick **I have saved these codes**). Each code works once, and they are shown only when created; the page warns when few are left and offers **Make new recovery codes**. An authenticator code can only be used once (replay is refused). Authenticator apps need the server secret; without it the page says so.
- **Emailed code** (**Add email codes**), where the server has email set up and your address is confirmed. A code lives 10 minutes and can be tried 5 times; at most 10 wrong codes per account in 15 minutes count across all sign-ins.
- At the second step (**One more step**) you can switch under **Other ways** between **Use my authenticator app**, **Use a passkey**, **Email me a code** and **Use a recovery code**. Settings shows which methods are on, and turns each one off separately (with your password and your second step, or a passkey).
- An administrator can require two-step sign-in for everyone. It applies at your next sign-in; if you have no method yet you are sent to a setup page first.
- Where enabled, **Sign in with an emailed code** is a password-free route: enter your username or address and the code that arrives. An account with an authenticator still has to give the authenticator code, and while two-step sign-in is required an account without an authenticator must use its password.
- A password reset or reset link never removes two-step sign-in, and a reset link or an emailed code is never accepted as the second step after itself.
- If your only second step is an emailed code, your mailbox alone protects the account; while the server cannot send mail you cannot sign in ("Two-step sign-in by email is not working right now…"). An authenticator app makes you independent of mail.
- With emailed codes as your only second step, the changes that ask for it (a new access token, adding a passkey or an authenticator app, linking an account, changing your email address, restoring a backup, deleting your account, turning emailed codes off) also ask for a code mailed for that change: press **Email me a code** under the field, then type the code (it works once, for 10 minutes). While the server cannot send mail, these changes wait until it can (or an administrator resets your two-step sign-in).

## Passkeys

A **passkey** signs you in with your fingerprint, face or device PIN instead of your password: kept in your phone or
computer, in a password manager that syncs it, or on a security key. Only a public key is stored on the server.

- **Add one** in Settings → Profile and sign-in → Ways to sign in → Passkeys (**Add a passkey**): give it a name, confirm with your password (plus
  your authenticator code, or a recovery code when your second step is a passkey), and your device asks for your
  fingerprint, face or PIN. You can add up to 20, rename them and remove them; each shows when it was added and last
  used and whether it is synced or on this device only. qinqin offers your device the post-quantum ML-DSA signatures
  first, so a phone, security key or password manager that supports one makes a quantum-safe passkey; any other
  device makes an ordinary one. Few devices offer ML-DSA yet.
- **Sign in** with **Use a passkey** on the sign-in page, or pick your passkey from the username field's
  suggestions where the browser offers it. No username or password is needed, and no second step: a passkey always
  checks your fingerprint, face or PIN, so it counts as both.
- **Second step:** once you have a passkey, signing in with your password also asks for the passkey (or a recovery
  code, or your authenticator code if you have one). Your first passkey therefore shows **10 recovery codes** when
  you have none yet: keep them.
- **Confirm with a passkey instead:** adding or removing a passkey, creating an access token, turning off the
  authenticator, making new recovery codes and deleting your account accept your passkey instead of the password.
- **One address:** a passkey belongs to the server's public address (Settings shows "Your passkeys work only at …").
  Passkeys need that address to be HTTPS with a domain name; otherwise the section says so. Opened at another address,
  the server tells you which one to use.
- **The Android app** does not offer passkeys yet (its web view cannot run them); your password and codes work there
  as before.
- **Lost passkey:** sign in with your password and a recovery code (or your authenticator), then remove it in
  Settings; or ask an administrator to reset your two-step sign-in, which removes all of your passkeys. Your password
  is never replaced by passkeys, so you can always sign in with it plus a second step.

### Locked out

Use a recovery code at the second step (with a lost passkey, too). If you have none, ask an administrator to reset your two-step sign-in (Server admin → Accounts), or the server owner can run `qinqin recover --username NAME --reset-mfa` ([Backup, recovery and the command line](Admin-backup-and-recovery)). If your only second step is an emailed code and the server's email is down, you cannot sign in until mail works.

## Changing your password

Settings → Profile and sign-in → Password. You enter the current password and a new one twice (the form ticks each rule as you type: at least 12 characters (an administrator may ask for more) with a number, an uppercase and a lowercase letter and a special character, not the username and, when a list is installed, not a common password). **Sign out on other devices** is ticked by default. On a new server the administrator signs in as `admin` (or the name the server owner chose) with the one-time password from the server's log ([Deploying](Admin-deploying#the-bootstrap-administrator)) and must choose a new password first. If an administrator gave you a temporary password, the app takes you to this page first and nothing else works until you change it.

Changing your password also revokes all your [access tokens](API-Access-tokens), so scripts that use one stop working until you give them a new token.

## Access tokens

Settings → Developer access: personal access tokens for your own scripts (read only or read and write, all workspaces or one, 7 to 365 days). Creating one asks for your password; the token is shown once. Logging out other devices, a password change or reset, and the administrator's security actions revoke them. See [API access tokens](API-Access-tokens).

## Profile picture

Settings → Profile and sign-in → Name and profile (the **Edit profile** page): **Choose a picture** opens your device's picker; on a phone or tablet **Take a photo** opens the front camera. A JPEG, PNG or WebP works; other files (GIF, SVG, HEIC, AVIF, BMP) and animated pictures do not. Crop it to the circle: drag the picture (mouse or finger), zoom with the slider, the mouse wheel or two fingers, or focus the crop area and use the arrow keys to move and `+` / `−` to zoom (Escape cancels). **Save picture** uploads the square you chose. **Replace picture** starts again, **Remove picture** goes back to the letter.

The picture shows on the account button of the top bar and the phone bar, in the account menu and in the administrators' user list; wherever there is no picture, or it cannot load (offline, for example), the first letter of your username stays. Everyone signed in to this server can see it; it is never public. The server decodes every upload and stores new square files (256 and 64 pixels), so nothing of the original file is kept: no location, camera data or other metadata. Limits: 5 MB per upload, 25 megapixels (half that for 16-bit pictures), 10 changes an hour. An administrator can remove a picture (recorded in the audit log). The picture is in [your data](Your-data) downloads and is deleted with your account.

## Email address

If the server's email policy is `optional` or `required`, set or change your address in Settings → Profile and sign-in → Ways to sign in → Email. Changing it needs your password and, if you have one, an authenticator code (or a passkey, or a sign-in with a linked account).

**Changing a confirmed address** takes both addresses: your current address gets a link to agree to the change (or to cancel it), and the new address gets a code that you enter in Settings, Account. Only when both have agreed does the address change; until then reset links and codes still go to the current address. Removing a confirmed address needs the link only. The request lasts 24 hours; Settings, Account shows what it still waits for and lets you cancel it, and changing your password or signing out everywhere cancels it too. If you no longer have access to your current address, ask an administrator to set the new one. When the change is done, open reset links are cancelled and the old address is told. A server without email cannot change a confirmed address this way (ask an administrator).

An address that is not confirmed yet changes at once, and the new address is unconfirmed until you enter the code mailed to it. An address belongs to the account that confirms it: neither registering nor changing your address tells you whether someone else uses it, so nobody can find out who has an account by trying addresses. If another account has already confirmed the address, entering the code says so, and you choose a different one. Reset links and sign-in codes only go to a confirmed address. With email policy `off` (the default) no address is asked for or shown.

## Mails in your language

The mails qinqin sends (password reset, sign-in codes, email confirmation, address changes) use your interface language from Settings → Language (a reminder mail uses the language of the workspaces it is about when they share one, set under **In this workspace** on the same screen); with "Browser default" a mail you trigger uses your browser's language, and English when the server has no mail text in it.

## Forgot your password

If the server has email, the sign-in page links "Forgot password?" and sends a one-time reset link, valid for one hour. Otherwise ask an administrator for a reset link. Using a reset link sets your password, signs you out everywhere and signs you in on this device.

## Deleting your account

Settings → Your data → Delete my account. The dialog shows what is removed: workspaces, study history, flashcards, journal entries, reader settings, your dictionary edits and sentences, library books with bookmarks and highlights and their files, the search index of your own texts, your profile picture, photo drafts, AI keys and usage, time-zone history, sessions, reset links and invites you created. Confirm with your password and by typing your username. Kept: admin-registered AI endpoints, installed packs and languages, and the audit log (your name becomes `deleted user #id`). The last active administrator cannot delete themselves. The full list, also for an administrator deleting someone else's account, is on [Accounts, registration and invites](Admin-users-and-registration#what-deleting-an-account-removes). Consider downloading [your data](Your-data) first.

## Sign-in throttling

Too many failed attempts are refused with a "try again in a moment" answer (HTTP 429). It does not reveal whether a username exists. Details for administrators: [Reverse proxy, rate limiting and trusted proxies](Admin-proxy-and-rate-limiting).
