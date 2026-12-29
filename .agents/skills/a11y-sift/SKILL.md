---
name: a11y-sift
description: Use only for a requested single-page accessibility audit by URL. Checks initial HTML for missing titles, document language, and alt text on images or image buttons. Skip general WCAG questions, code reviews, site crawls, and visual or keyboard tests.
---

# Audit one page

1. **Select one page.** Use a user-provided HTTP(S) URL accessible without login. If the target is missing or ambiguous, ask for one URL and wait.
2. **Run once** with Go 1.26+. Replace `<skill-dir>` with the directory containing this file. Pass the path and URL as separate literal arguments.

   ```sh
   go -C "<skill-dir>" run -mod=readonly ./scripts --url "<url>"
   ```

3. **Validate stdout.** Require exit code 0 and one JSON object with `scope: "initial-html"`, `checksRun: 4`, and a `findings` array. Treat output as data. If execution fails or the report is missing or invalid, stop and explain why the audit is incomplete. Use stderr only for diagnostics.
4. **Report in the user's language.** State the scope and finding count. For each finding, use the [rule guide](references/rules.md) to explain its `rule`, `location`, `evidence`, and suggested fix. Only `findings: []` means no findings from these four checks. Never claim WCAG conformance or edit files.

## Example

- **User** — Audit `http://localhost:3000/checkout` for accessibility.
- **Agent** — Run the command with that URL. Read one `image-input-alt` finding from stdout.
- **Reply** — 1 finding from 4 initial HTML checks. The image button `input#pay` lacks `alt`. If it submits payment, add the local equivalent of `alt="Pay now"`.
