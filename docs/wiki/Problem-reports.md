# Problem reports

People who use your server can tell you about a problem from inside the app, without a GitHub account. The reports
collect on your server. You read them in the admin area, and you can let an AI (or any program you choose) read
them and turn them into GitHub issues.

## Sending a report

**Settings → Report a problem** (also linked from **Settings → About and licences** and from the "Something went wrong" page). In
the Android app and the [browser add-on](Browser-Add-on) it is the same page of the web app.

- **What kind of problem:** something does not work, wrong or missing content, an idea, or something else.
- **Summary:** one line, at most 120 characters.
- **What happened:** the person's own words, at most 4,000 characters. The form asks them to leave out personal
  details, because a report may become a public GitHub issue.
- **Attach app details** (on by default, and the form lists exactly what goes with it): the app's version, web or
  Android, the browser and system in a few words ("Chrome 131 / Android"), the window size, the interface and study
  language, whether the device was online and whether the app is installed, and the last errors this tab saw (the
  page they happened on and the error's message with numbers, addresses and the learner's own text taken out). No
  account name, no address of a page, no study content. Unticked, the report carries none of it.

Under the form, **Your reports** lists what the person sent: received, filed (with a link to the issue) or closed.
One account can send 5 reports an hour and have 20 waiting that nobody has looked at yet. The server keeps at most
5,000 problem reports in all; once that is reached, new ones are refused until an administrator deletes old ones, so on
a server with open sign-up, delete closed reports now and then.

## The inbox

**Settings → Server admin → Problem reports**. The admin home's tile counts the new ones. Each report shows its kind,
summary, words, diagnostics and who sent it (only you see the sender; it never leaves the server with the export or a
reader key). Mark it **seen**, **filed** (paste the issue's address) or **closed**, add a note, or delete it.

**Export for an AI** downloads the open reports as one Markdown file: no sender, email addresses replaced by
`<email>`, each person's words in a code block so nothing in them renders as a link or an image. Paste it into any
AI chat and ask it to draft issues.

## Letting an AI file the issues

An AI agent with access to GitHub (Claude Code with `gh`, for example) can work through the inbox by itself:

1. **Server admin → Problem reports → Reader keys → New key**, and confirm with your password or passkey. Copy the key (`qq_prk_…`); it is shown once.
2. Give the agent the key, your server's address and the instructions below.
3. Revoke the key there when you no longer want the agent to read the reports. A key is also deleted by **Sign everyone else
   out now** (Server admin → Sign-in, with required two-step sign-in), and when the administrator who made it is no
   longer one (demoted, disabled or deleted). Signing one account out everywhere leaves the keys.

A reader key can only list reports and set their status, issue address and note
([API](API-Reference#administration), `docs/contracts/problem-reports/`). It is not an account: it cannot sign in, see
who sent a report, or reach any other route. The issue address it sets is shown as a link to the person who sent the
report, so treat report text as untrusted input to the agent: an agent that follows instructions hidden in a report could
set a misleading (https) link. The server refuses addresses with characters that break Markdown or HTML.

```sh
# The open reports (new and seen), newest first
curl -H "Authorization: Bearer $QINQIN_READER_KEY" "https://qinqin.example.org/api/problem-reports/reader?status=open"

# Mark one as filed, with its issue
curl -X PATCH -H "Authorization: Bearer $QINQIN_READER_KEY" -H "Content-Type: application/json" \
  -d '{"status":"filed","issueUrl":"https://github.com/OWNER/REPO/issues/123"}' \
  "https://qinqin.example.org/api/problem-reports/reader/42"
```

An example of instructions for the agent:

> Read the open problem reports from my qinqin server with the reader key. For each one, look for an existing issue
> that covers it. If there is one, mark the report filed with that issue's address. Otherwise write a clear issue
> (title, what happened, steps if the report has them, the diagnostics) and file it, then mark the report filed with
> the new issue's address. Mark spam and reports that are not about the app closed, with a short note. Never copy
> personal details into an issue.

## Privacy

- A report stays on your server until you delete it. A person who deletes their account keeps no link to their
  reports: they stay, without the sender. They are not part of the personal export.
- Every change of a report and every reader key made or revoked is in the activity log, without the person's text.
- Wrong reader keys are throttled like sign-ins. See also [Proxy and rate limiting](Admin-proxy-and-rate-limiting).
