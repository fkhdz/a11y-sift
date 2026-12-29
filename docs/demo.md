# Record a 25-second checkout demo

Show how one missing attribute affects the report. The [timed script](demo.sh)
runs the real Go CLI twice and reads the changed button from two local HTML
files. It leaves both files untouched. The recording works without an agent
session or an API key.

## Set up before recording

Use Go 1.26+, Python 3, and Bash. Git Bash works on Windows. Open two
terminals at the repository root. For the recording pane, use a high-contrast
theme, a readable monospace font, and at least **96 columns by 32 rows**.
Keep the server log outside the frame.

**Terminal 1** · Serve only the checkout examples.

```sh
python -m http.server 8765 --bind 127.0.0.1 --directory .agents/skills/a11y-sift/tests/testdata
```

If your Python executable is named `python3`, use that instead of `python`.

**Terminal 2** · Warm the Go build cache and confirm the first report
contains one `image-input-alt` finding at `input#pay`.

```sh
go -C .agents/skills/a11y-sift run -mod=readonly ./scripts --url "http://127.0.0.1:8765/checkout-before.html"
```

## Shot list

| Time | On screen | Optional narration |
| --- | --- | --- |
| 00–02 s | Open on the checkout question. | “Can you spot the missing button label?” |
| 02–09 s | Run the first audit. Hold on `input#pay` and `missing alt`. | “Four quick checks point straight to the payment button.” |
| 09–15 s | Reveal the original line, then the corrected line with `alt="Bayar sekarang"`. | “The button submits payment. Give that action a name in the page’s language.” |
| 15–20 s | Run the same audit on the corrected example. | “Run it again. The findings array is empty.” |
| 20–25 s | Keep the new report visible with the scope reminder. | “Next, check keyboard access and contrast.” |

The script changes to the skill directory so the commands fit on one line.
The two URLs use the [before](../.agents/skills/a11y-sift/tests/testdata/checkout-before.html)
and [after](../.agents/skills/a11y-sift/tests/testdata/checkout-after.html)
fixtures. The developer supplies the fix. The scanner only reads the HTML.

## Capture

**Screen recorder** · Frame terminal 2, start recording, and run the command
below. Trim from the title to the final pause. Keep the plus and minus signs
visible so the change is clear without color.

```sh
bash docs/demo.sh
```

**[asciinema](https://docs.asciinema.org/manual/cli/quick-start/) and [agg](https://docs.asciinema.org/manual/agg/usage/)** · Record only the demo command and render the local cast as a GIF.

```sh
asciinema rec -c "bash docs/demo.sh" docs/demo.cast
asciinema play docs/demo.cast
agg --font-size 18 docs/demo.cast docs/demo.gif
```

Keep playback at normal speed with idle-time trimming disabled. The pauses
give viewers time to read both reports. Stop the server with Ctrl+C.

## Update the recording

The [README](../README.md) embeds [docs/demo.gif](demo.gif). When replacing
the GIF, verify that its alt text and the written comparison still describe
the recording for readers who skip animation.
