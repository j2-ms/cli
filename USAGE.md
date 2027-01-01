# Add a command

Start with the working [Go](example/main.go) or [Python](example/__main__.py)
example. It adds `shelf check notes` to a fictional backup tool. The
existing history command supplies the next step when a check is
inconclusive. Change the width from 44 to 80 and run the example again.
The same commands should line up side by side with their descriptions.

## Describe the result

Give `Renderer.Render` in Go or `Renderer.render` in Python one or more
sections. The return value is text for the stream you choose. A nonempty
result ends with a newline.

| What the operator needs | What to supply |
| --- | --- |
| A group of tasks or a report | A `Section` with a title and any of the following parts, in order |
| A target | A `Field` for each label and readable value |
| An explanation | `Text` in Go or `text` in Python, one sentence or paragraph per entry |
| Help entries | A list of `Command` values with complete invocations and descriptions |
| Findings | A `Check` for each observation, with a name, result and optional detail |
| A way forward | A `NextStep` with a heading, optional explanation and optional literal command or URL |

Use `Failed` for evidence against a condition, `Unverified` for missing
evidence and `Passed` for evidence in its favor. In Python use
`Result.FAILED`, `Result.UNVERIFIED` and `Result.PASSED`. The renderer
counts the rows, puts problems first and keeps the order within each
group. An unspecified result is unverified. An empty list adds no
summary. If the inventory was unreadable, supply a check that says so.
Compare [missing evidence](testdata/doctor-44.txt) with
[all checks passed](testdata/passed-44.txt).

Validate targets and quote command arguments for the intended shell
**in the application**. Only pass public display text. The renderer
replaces controls and invisible direction changes in prose with `?`.
It withholds a command or literal containing these characters, since
removing them could change what someone copies. Valid literals retain
spaces and quoting and stay on one logical line even in a narrow window.

## Choose the stream

Use a renderer per human output stream. Supply its width in columns
(default 80). Widths are estimates, especially for combined emoji.

- Set `Terminal` / `terminal` for a terminal. Leave it false for a pipe,
  file or captured log. The default is plain text.
- A capable terminal gets color and symbols. Setting `NO_COLOR`, even
  to an empty value, or a missing, dumb or unknown `TERM` gives plain
  text. Set `ASCII` / `ascii` for ASCII cues without color. This leaves
  names in their original language. Linux and VT consoles use ASCII
  cues by default.
- Set `Interactive` / `interactive` only if the application can ask a
  person on the selected streams. A terminal alone never enables input.
  Machine modes bypass the renderer. Keep parsing, JSON, stdout, stderr
  and exit codes in the application, including on partial results and errors.

## Ask before a change

Show the current target, impact, what stays and any recovery limits.
The application supplies the effect of declining. The renderer puts it
before the question and always treats Enter as no. Give the review a
visible title, paragraph or field value. A list of checks alone leaves
the proposed change unexplained. Blank characters such as a Hangul filler
or an empty Braille cell don't count as visible text. The application must
still check that the operator can distinguish the target, especially when
its name comes from another system.

In Go, pass in the application's context, output writer and line reader.
The reader must return the original newline and unblock on cancellation.
For example, an application using a buffered reader can call
`input.ReadString('\n')` inside its interruptible read function.

```go
import (
    "context"
    "io"

    "github.com/j2-ms/cli"
)

func askStart(ctx context.Context, out io.Writer, readLine func() (string, error),
    terminal, canAsk bool) cli.Answer {
    view := cli.Renderer{Terminal: terminal, Interactive: canAsk}
    review := cli.Section{
        Fields: []cli.Field{{Label: "Host", Value: "cedar"}},
        Text: []string{
            "Publish scout's profile and start scout now and after reboot.",
            "Your saved instructions won't change.",
        },
    }
    return view.Ask(ctx, cli.Question{
        Review:  review,
        Prompt:  "Publish profile and start scout?",
        OnEnter: "leave scout stopped",
    }, out, readLine)
}
```

In Python, pass a reader that preserves line endings. For a terminal
using UTF-8, `sys.stdin.buffer.readline` keeps a partial line at EOF
distinct from pressing Enter. Avoid `input()` and universal newline
conversion here. This example asks only when all three streams are on
terminals. It records the answer without starting anything.

```python
import sys

from shared_cli import Field, Question, Renderer, Section

out = sys.stderr
view = Renderer(
    terminal=out.isatty(),
    interactive=sys.stdin.isatty() and sys.stdout.isatty(),
)

q = Question(
    review=Section(
        fields=[Field("Host", "cedar")],
        text=["Publish scout's profile and start scout now and after reboot.",
              "Your saved instructions won't change."],
    ),
    prompt="Publish profile and start scout?",
    on_enter="leave scout stopped",
)
answer = view.ask(q, out, sys.stdin.buffer.readline)
```

Use the four outcomes explicitly. The components never start a change.

| Go | Python | What the application knows |
| --- | --- | --- |
| `NotAsked` | `Answer.NOT_ASKED` | No interaction. Check the two stream settings and the review, prompt and Enter explanation. |
| `No` | `Answer.NO` | The operator chose no or pressed Enter. Explain what was saved and how to return. |
| `Interrupted` | `Answer.INTERRUPTED` | Input or output stopped. No approval. |
| `Yes` | `Answer.YES` | A complete affirmative answer to this review only. Recheck authority, target and impact before acting. Ask afresh on change. |

Only `y` or `yes` followed by LF or CRLF can produce yes. Case doesn't
matter. A typo prompts again without printing the rejected value. Use
the application's private input path for credentials.

Keep an interruption **during a question** separate from a lost response
**after an action may have started**. In the latter case the product
checks its records and the target. Offer a [status check](testdata/return-44.txt)
before any retry. A running worker still leaves the
[reply check](testdata/status-44.txt) open.

## Ship a reviewed revision

Pin the full reviewed commit in each product's build. Choose a revision
that includes [LICENSE](LICENSE). The `v0.1.0` release predates that
file. Update the pin, source and notices together so you can review the
diff and roll back to the previous set.

Give recipients a copy of the Apache License, Version 2.0. Retain
applicable notices and add a prominent note to each file you modify
stating that you changed it. If your product already includes the
license text, you can identify the library in your notices like this.

```text
j2-ms CLI (https://github.com/j2-ms/cli) is licensed under Apache-2.0.
```

- **[Stacksmith](https://github.com/j2-ms/stacksmith/issues/73)** can
  import `github.com/j2-ms/cli` in its human output code. In the build
  checkout, with the commit in `revision`, run
  `go get "github.com/j2-ms/cli@$revision"`, `go mod tidy` and
  `go mod verify`. Review and commit `go.mod` and `go.sum`, including
  the Unicode width dependency. Identify j2-ms CLI in the product's
  notices and include `LICENSE` and `PATENTS` from the selected version
  of `golang.org/x/text`. Embed the license and notices in the single
  executable and check them offline with `stacksmith licenses`.
- **[Buzz Server](https://github.com/j2-ms/buzz-server/issues/111)** can
  copy [shared_cli.py](shared_cli.py) unchanged into
  `buzz_server/shared_cli.py` at build time. Import it from the operator
  CLI. It can print `shared_cli.LICENSE_TEXT` directly for offline
  reading without adding an archive member.
  With the [v0.18.0 builder](https://github.com/j2-ms/buzz-server/blob/v0.18.0/buzz_server/release.py#L30-L125),
  add `shared_cli` to `COMMAND_MODULES` to keep the member count unchanged.
  Keep the 64-member and 8 MiB limits and the
  [worker allowlist](https://github.com/j2-ms/buzz-server/blob/v0.18.0/buzz_server/worker_payload.py)
  intact. Check that the worker bundle is unchanged.

Test the packaged product through its usual installer and updater in a
disposable environment. Check existing installations as well as first
use, and compare the product's script output and exit codes. No operator
needs to fetch these sources or install another interpreter.
