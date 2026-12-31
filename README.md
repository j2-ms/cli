# j2-ms CLI

Shared terminal components for [Stacksmith](https://github.com/j2-ms/stacksmith),
[Buzz Server](https://github.com/j2-ms/buzz-server) and the next CLI we build.
Someone who knows one should recognize where to start, when to answer a
question and how to pick up after a disconnect in the others.

**Design stage.** There is no package to install yet. We’re starting with
[three examples in Go and Python](https://github.com/j2-ms/cli/issues/1).
The [vision](VISION.md) describes the experience we want. The
[glossary](UBIQUITOUS_LANGUAGE.md) gives contributors a common vocabulary.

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
2. **Choose the components.** A status command might need a heading, a
   target field, named checks and a command to investigate a problem. A
   change may also need a review and a question. Keep private input in
   your application.
3. **Try the transcript.** Read it at 44 and 80 columns and without color
   or symbols. Can someone find the target, explain the result and copy
   the next command? Check the actual program’s pipes, JSON and exit codes
   separately.

Bring an example to [the issue tracker](https://github.com/j2-ms/cli/issues)
if a component is missing. Use fictional data. Include the moment someone
gets stuck and what they need to know there.

## How we’ll share the work

We’ll use common examples and tests to guide two native implementations.
Stacksmith can compile the Go components into its executable. Buzz Server
can ship standard-library Python with its existing installer. Operators
should never need a second runtime or a checkout of this repository.
Each product can pin a reviewed version and upgrade on its own schedule.
Fix shared behavior here so the next product gets the fix too.

Each product keeps its own commands, checks, permissions, actions and
script interface. Follow adoption in
[Stacksmith](https://github.com/j2-ms/stacksmith/issues/73) and
[Buzz Server](https://github.com/j2-ms/buzz-server/issues/111).

The [engineering principles](https://github.com/j2-ms/handbook/blob/main/PRINCIPLES.md),
[CLI guidance](https://github.com/j2-ms/handbook/blob/main/experiences/cli.md)
and [installation lifecycle](https://github.com/j2-ms/handbook/blob/main/experiences/installed-software.md)
guide the design.
