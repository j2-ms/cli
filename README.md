# j2-ms CLI

Shared terminal components for [Stacksmith](https://github.com/j2-ms/stacksmith),
[Buzz Server](https://github.com/j2-ms/buzz-server) and the next CLI we build.
Someone who knows one should recognize where to start, when to answer a
question and how to pick up after a disconnect in the others.

Use the [Go package](render.go) or the [standard-library Python module](shared_cli.py)
to show grouped help, named checks and a decision. The
[example conversations](testdata/README.md) show what an operator sees
after a typo, a refusal or a lost connection. They’re proposals for the
two products. There’s no separate tool for operators to install.

## Try a command

From the repository root, pick one of these examples. Both print the
same help and result for a fictional backup tool. They don’t read or
change any backups.

| Language | Run the example | Read the source |
| --- | --- | --- |
| Go 1.26+ | `go run ./example` | [`main.go`](example/main.go) |
| Python 3.12+ | `python3 -B -m example` | [`__main__.py`](example/__main__.py) |

On Windows, use `python` in place of `python3`. Look for the new
`shelf check notes` entry. Can you tell why the file list passed but
the contents still need checking?

## One help section, two widths

Take the grouped layout of [Buzz Server’s help](https://github.com/j2-ms/buzz-server/blob/v0.18.0/buzz_server/cli.py#L43-L107).
Here’s how a section of Stacksmith help could look at 80 columns.

```text
Get started
  stacksmith setup    Start or continue setup on this host
  stacksmith doctor   Check health and access
```

At 44 columns the same entries still leave each command easy to copy.

```text
Get started
  stacksmith setup
    Start or continue setup on this host
  stacksmith doctor
    Check health and access
```

The application supplies the heading, commands and descriptions. A
renderer chooses the spacing, alignment, line breaks and emphasis. The
result stays in terminal scrollback.

## Adding a command to your CLI

1. **Write the conversation.** Put the task in a help section. In the
   command’s own help, show what it needs, what it changes and a realistic
   invocation. Sketch a useful result, a way out of a mistake and a
   return to an existing installation.
2. **[Choose the components](USAGE.md).** A status command might need a
   heading, a target field, named checks and a command to investigate
   a problem. A change may also need a review and a question. Keep
   private input in your application.
3. **Try the transcript.** Read it at 44 and 80 columns and without color
   or symbols. Can someone find the target, explain the result and copy
   the next command? Check the actual program’s pipes, JSON and exit codes
   separately.

Missing a component? [Show where someone gets stuck and propose a change](CONTRIBUTING.md#start-with-a-conversation).
Use fictional data.

## Run both suites

Both suites read [the same inputs](testdata/examples.json) and compare
the results with the [plain transcripts](testdata/README.md). From this
directory, run the following commands. Go fetches the pinned Unicode
width package on the first build. Python needs no packages from pip.

```sh
gofmt -l .
go vet ./...
go test -shuffle=on ./...
python3 -B -m unittest discover -v
python3 -B -m testdata.parity
```

`gofmt -l .` should print no paths. The last command uses both toolchains
to [compare the renderers](testdata/README.md#compare-the-renderers).
Each language's own tests run independently.

When changing a conversation, review the transcript first, then check
both implementations. Test what happens when a reader returns with work
already saved. Keep real names, credentials and private answers out of
examples and test output.

## Ship with your CLI

[Pin a reviewed revision](USAGE.md#ship-a-reviewed-revision) in the
product build. Stacksmith can compile the Go components into its
executable. Buzz Server can include one Python module in its existing
operator archive. Neither installation needs a checkout, another runtime
or a separate download for the components.

Each product keeps its own commands, checks, permissions, actions and
script interface. Follow adoption in
[Stacksmith](https://github.com/j2-ms/stacksmith/issues/73) and
[Buzz Server](https://github.com/j2-ms/buzz-server/issues/111).

See the [vision](VISION.md), [glossary](UBIQUITOUS_LANGUAGE.md) and
[contributor guide](CONTRIBUTING.md) for the design and engineering guidance.

## License

The Go package, Python module, examples and documentation are licensed
under the [Apache License, Version 2.0](LICENSE). The standalone Python
file includes the full text in `shared_cli.LICENSE_TEXT`. See how to
[ship the license and notices with your CLI](USAGE.md#ship-a-reviewed-revision).
