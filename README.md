# linkedin-message-lint

A small Go command-line linter for LinkedIn outreach messages. Run it on the lines of a sequence **before** it goes into a sender tool,
to catch the mistakes that are cheap to fix on a file and embarrassing once sent: a message over the character limit,
an unfilled `{{first_name}}`, spintax that was never resolved, stray links, too many emoji or exclamation marks.
Standard library only, one binary.

```bash
go build -o linkedin-message-lint .
./linkedin-message-lint messages.txt          # one message per line
./linkedin-message-lint --max 200 --json < messages.txt
```

## Example (live run, 27 Nov 2026)

```
$ printf 'Hi Dana, I saw your team is hiring two SDRs.\nHi {{first_name}}, GREAT NEWS TODAY!! see https://example.com\n{Hi|Hello} Sam\n' | ./linkedin-message-lint
line 2  error placeholder unfilled merge field: {{first_name}}
line 2  warn  links       1 link(s), allowed 0
line 2  warn  exclamation 2 exclamation marks, allowed 1
line 2  warn  all-caps    3 ALL-CAPS words
line 3  error spintax     unresolved spintax: {Hi|Hello}
3 message(s), 2 error(s), 3 warning(s)
```

Exit code is 1 when any message has an error (length, placeholder, spintax, empty), so it can run in CI or a pre-send script. Warnings do not change the exit code.

## Rules and flags

| Rule | Severity | Default |
|---|---|---|
| `length`: characters (not bytes) over the limit | error | `--max 300` |
| `placeholder`: `{{x}}`, `[First Name]`, `<name>`, `%NAME%`, `${name}` left in the text | error | |
| `spintax`: `{a\|b}` left unresolved | error | |
| `empty` | error | |
| `links` | warn | `--max-links 0` |
| `emoji` | warn | `--max-emoji 2` |
| `exclamation` | warn | `--max-exclamations 1` |
| `all-caps`: more than one ALL-CAPS word | warn | |
| `whitespace`, `case` | warn | |

The character limit differs by account type and message kind, and it changes: **set `--max` to the limit your own account shows**; 300 is only the default.
Every threshold is a flag, so the linter encodes your house style rather than ours.

## Related

If your sequences run through a LinkedIn outreach tool, the OneGTMLab directory reviews four of them (Aimfox, Dripify, Expandi and HeyReach),
each with its API, plans and MCP support read from the vendor's own pages: [LinkedIn outreach tools and APIs](https://www.onegtmlab.dev/tool-directory/linkedin-outreach).
Glossary background: [spintax](https://www.onegtmlab.dev/glossary/spintax), [hyper-personalization](https://www.onegtmlab.dev/glossary/hyper-personalization)
and [LinkedIn InMail](https://www.onegtmlab.dev/glossary/linkedin-inmail).

## Test

```bash
go test ./...
```

## Licence

MIT. Made by [OneGTMLab](https://www.onegtmlab.dev), GTM engineering for B2B teams.
