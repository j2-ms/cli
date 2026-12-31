# Vision for j2-ms CLI

I’ve used Buzz Server for months. Today I’m setting up a host with
Stacksmith for the first time. I open a narrow SSH window and run help.
I recognize the groups of tasks and the commands underneath them. One
line tells me that setup also works when I come back halfway through.

That familiarity should carry through every command, from the first
check to the last step of an uninstall. The examples below illustrate
the design with a fictional host and agent.

## What needs my attention?

I run `stacksmith doctor` on cedar. The summary accounts for every check.
I can tell what the tool knows and what I need to find out before making
a change.

```text
Health and access on cedar
1 unverified, 2 passed

Unverified  Maintenance journal
  I couldn’t read the journal. An earlier
  update may be unfinished.

Passed      Docker inventory
Passed      Tailscale connection

Before upgrading
  Ask the host administrator to check for
  interrupted maintenance on cedar.
```

I can ask for more evidence with `--verbose`. The ordinary result already
gives me the names and the consequence of the missing information.

## Is it waiting for me?

While the CLI works, it names the current step. When it needs a decision,
it tells me what will change, what will stay and how to decline. I can
take my time. If I mistype an answer, I can correct it in place.

In this example I’ve saved my settings. Both services are stopped.

```text
Host: cedar
Start Portainer and Traefik here.
Allow your laptop and phone to reach
the Portainer sign-in page.
Your saved settings won’t change.

Press Enter to leave both stopped.
Start both services? [y/N] yse
  Enter y for yes or n for no.
Start both services? [y/N] n

Your settings are still saved.
Neither service started.

To continue setup on this host
  stacksmith setup
```

The next morning I run that command. Someone else has started Traefik.
Stacksmith checks the host, the running service and the saved access
settings before offering the remaining step.

```text
Host: cedar
Found your saved settings.
Traefik is running and will stay up.
Portainer is still stopped.

Start Portainer with the saved settings.
Allow your laptop and phone to reach
the Portainer sign-in page.

Press Enter to leave Portainer stopped.
Start Portainer? [y/N]
```

I can see what changed before making a fresh decision. If Stacksmith
can’t verify the running service, it gives me a way to investigate and
leaves both services alone. My saved settings and today’s sign-in never
grant permission to start a service.

## What happened while I was away?

Yesterday I lost my connection while Buzz Server was starting an agent.
I want to know whether it started. Telling me to repeat the action could
make matters worse.

```text
I couldn’t confirm that scout started.
Check its status before trying again.

  buzz-server status scout
```

A running worker still leaves one question open. Can scout reply in
Buzz? The product knows how to check that. The shared components help
it show the difference between what it observed and what I set out to do.

## What a command author gets

I describe the task once. The same components handle help, progress,
questions, mistakes, results and recovery. I can start with one command
in an existing product. I don’t have to replace its parser, change its
installer or take over the whole screen.

- **Layout follows meaning.** Group related tasks under short headings.
  Align rows when they fit. Use colons for fields and space between
  sections. Wrap prose. Put a command to copy on its own line without
  a prompt, decoration or inserted breaks.
- **Words carry the result.** In a capable terminal, follow Buzz Server’s
  cues, including cyan section headings, a green check for success, a
  yellow warning and a red cross for errors. Keep questions distinct from
  progress. Respect `NO_COLOR` and support ASCII symbols. Reading the
  lines aloud or redirecting them should preserve the meaning.
- **The application makes the decisions.** It selects the target, checks
  access, protects secrets, validates a proposed change and verifies the
  result. It supplies safe, correctly quoted commands. The renderer keeps
  external text from controlling the terminal. A prompt can report an
  answer or an interruption. The application must enforce permissions
  and check that the action still matches what the operator approved.
- **Scripts keep working.** The application selects when to prompt and
  where to write. Machine output bypasses human formatting. Each product
  keeps its data formats, streams and exit codes, including for partial
  results and errors.

## How we’ll know it works

Start with [help, checks and a decision](https://github.com/j2-ms/cli/issues/1).
Give the Go and Python implementations the same inputs. Check that a
reader can find the same facts, choices, defaults and intact commands at
44 and 80 columns, in plain text and in a pipe. Test an even narrower
window, long names and control characters in external text. Exercise a typo,
Enter, Ctrl+C, end of input and a lost connection. None may approve a
change by accident.

Then try each product from its installed entry point. Ask someone to
start a task, walk away and return without coaching. Watch where they
pause and what they try to copy. Record what people did separately from
what a test or an agent checked. Bring improvements back to the common
examples so the next CLI benefits too.
