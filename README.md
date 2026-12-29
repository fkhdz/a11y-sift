# A11y Sift

**Catch missing titles, language tags, and alt text with one agent prompt or one Go command.**

[![License: MIT](https://img.shields.io/badge/License-MIT-167D64)](LICENSE)
[![CI status](https://github.com/fkhdz/a11y-sift/actions/workflows/ci.yml/badge.svg?branch=main)](https://github.com/fkhdz/a11y-sift/actions/workflows/ci.yml)
[![Go 1.26 or newer](https://img.shields.io/badge/Go-1.26%2B-007D9C?logo=go&logoColor=white)](.agents/skills/a11y-sift/go.mod)

[Quick install](#quick-install) · [Try it locally](#try-it-locally) · [How it works](#how-it-works) · [Contributing](#contributing)

![A11y Sift flags missing alt text on input#pay. After the button gets an Indonesian label, the four initial HTML checks return no findings.](docs/demo.gif)

## Before and after

A checkout button can look right and still lack a text alternative.
A11y Sift checks the page’s initial HTML for four accessibility issues
and points to the element you need to fix.

```diff
- <input id="pay" type="image" src="bayar.png">
+ <input id="pay" type="image" src="bayar.png" alt="Bayar sekarang">
```

| Checkout | What the agent reports |
| --- | --- |
| [Before](.agents/skills/a11y-sift/tests/testdata/checkout-before.html) | **1 finding** · `input#pay` is missing `alt`. |
| [After](.agents/skills/a11y-sift/tests/testdata/checkout-after.html) | **0 findings** across the same four checks. |

The example page is in Indonesian. “Bayar sekarang” means “Pay now.”
The decorative image keeps `alt=""` in both versions.

[Run the 25-second terminal demo](docs/demo.md) · [See the JSON report](.agents/skills/a11y-sift/references/rules.md#output-contract)

## Quick install

Install [Go 1.26 or newer](https://go.dev/dl/) and Git. Run the command for
your agent from the project where you want to use the skill. Go downloads
the parser dependencies on the first run.

**[Gemini CLI](https://geminicli.com/docs/cli/skills/)**

```sh
gemini skills install https://github.com/fkhdz/a11y-sift.git --path .agents/skills/a11y-sift --scope workspace
```

Run `gemini skills list` in the trusted workspace to confirm discovery.
In an open session, use `/skills reload`.

**[Cursor](https://cursor.com/docs/context/skills)**

```sh
npx skills add fkhdz/a11y-sift --skill a11y-sift -a cursor
```

**[Claude Code](https://code.claude.com/docs/en/skills)**

```sh
npx skills add fkhdz/a11y-sift --skill a11y-sift -a claude-code
```

The Cursor and Claude Code commands use the [Skills CLI](https://github.com/vercel-labs/skills)
through Node.js. To install manually, copy the entire
[skill folder](.agents/skills/a11y-sift/) into `.agents/skills/a11y-sift/`
for Cursor or `.claude/skills/a11y-sift/` for Claude Code. Keep `go.mod`,
`scripts/`, and `internal/` together with `SKILL.md`.

## Try it locally

From the root of this repository, serve the two checkout examples on
loopback. Python 3 is only needed for this local server.

```sh
python -m http.server 8765 --bind 127.0.0.1 --directory .agents/skills/a11y-sift/tests/testdata
```

**Ask your agent**

> Audit http://127.0.0.1:8765/checkout-before.html for accessibility.
> Which element needs attention, and what should I change?

**Example response**

> I found one issue in four initial HTML checks. The image button
> `input#pay` has no `alt` attribute. If it submits payment immediately,
> add `alt="Bayar sekarang"` to describe the action in the page's language.

**Run the same check directly** from a second terminal at the repository root.

```sh
go -C .agents/skills/a11y-sift run -mod=readonly ./scripts --url "http://127.0.0.1:8765/checkout-before.html"
```

```json
{
  "scope": "initial-html",
  "checksRun": 4,
  "findings": [
    {
      "rule": "image-input-alt",
      "location": "input#pay",
      "evidence": "missing alt"
    }
  ]
}
```

Change the filename to `checkout-after.html` and run again. Expect
`"findings": []`. Stop the server with Ctrl+C.

**Exit codes** · `0` means the audit completed, even with findings. Read the
JSON on stdout. On `1`, read stderr and discard any partial output. In
automation, check the length of `findings` to decide whether to block a build.

## How it works

A11y Sift packages a small Go CLI as an [Agent Skill](https://agentskills.io/specification).
The CLI makes one GET request and parses the initial HTML. The agent explains
each finding and suggests a fix. Your source files stay untouched.

| Rule | What triggers a finding |
| --- | --- |
| `page-title` | The `<title>` in the document head is missing or blank. |
| `html-lang` | The root `<html>` element has a missing or blank `lang`. |
| `img-alt` | An `<img>` lacks an `alt` attribute. An empty attribute is allowed. |
| `image-input-alt` | An `<input type="image">` has a missing or blank `alt`. |

Use the final HTTP(S) URL of a page that needs no login. The response must
be `text/html`, arrive within 10 seconds, and fit in 2 MiB after decompression.
The scanner skips redirects, linked assets, and JavaScript execution.

**Scope** · A clean report covers these four structural checks. You still
need to review text quality, rendered content, contrast, and keyboard
navigation before drawing conclusions about WCAG conformance.

### Project layout

The installable package lives in [`.agents/skills/a11y-sift/`](.agents/skills/a11y-sift/).

| Path inside the package | Purpose |
| --- | --- |
| [`SKILL.md`](.agents/skills/a11y-sift/SKILL.md) | Tells the agent when to run the CLI and how to read results. |
| [`scripts/`](.agents/skills/a11y-sift/scripts/) | Parses arguments, writes JSON, and sets exit codes. |
| [`internal/audit/`](.agents/skills/a11y-sift/internal/audit/) | Fetches the page, decodes HTML, and applies the four rules. |
| [`references/`](.agents/skills/a11y-sift/references/rules.md) | Documents the report format, rule IDs, and suggested fixes. |
| [`tests/`](.agents/skills/a11y-sift/tests/) | Holds fixtures, standalone CLI tests, and manual agent checks. |

## Contributing

Found a false positive? Include a small HTML example, the actual finding,
and the result you expected. For a code change, add a regression test and
run the suite from the repository root.

```sh
go -C .agents/skills/a11y-sift vet ./...
go -C .agents/skills/a11y-sift test -mod=readonly -count=1 -cover ./...
```

[CI](.github/workflows/ci.yml) runs on Linux and Windows for pushes and
pull requests. Tests use local servers and need no agent credentials.
See the [contribution guide](CONTRIBUTING.md) and
[Gemini CLI test prompts](.agents/skills/a11y-sift/tests/MANUAL.md).

## License

[MIT](LICENSE) © 2026 A11y Sift contributors.
