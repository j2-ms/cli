# Try the conversations

These are proposed excerpts for two products, with a fictional host and
agent. The numbers in the filenames are terminal widths. Read them without
color first. The typed answers and `^C` represent what an operator would
see in a terminal.

1. **Find the task.** You lost your place in setup. Look at
   `stacksmith --help` at [80](help-80.txt), [44](help-44.txt) and
   [20](help-20.txt) columns. Which command would you use? Now try
   [`buzz-server setup --help`](setup-44.txt) with a saved agent and
   with a new one. Can you copy each command and the guide URL?
2. **Understand the result.** Before upgrading cedar, read
   `stacksmith doctor` at [20](doctor-20.txt), [44](doctor-44.txt) and
   [80](doctor-80.txt) columns. What passed? What's still unknown and
   who can check? Compare [all passes](passed-44.txt) with
   [several problems](mixed-80.txt).
3. **Make a decision.** You've approved creating scout on cedar. Its
   instructions are saved and it's stopped. You haven't approved a start.
   Try [a typo and a refusal](decline-44.txt), [Enter](enter-80.txt)
   or [Ctrl+C](interrupt-44.txt). What changed? How can you continue?

   Now imagine a different visit. You said yes and lost the connection
   during startup. You reconnect to cedar with the same login and run
   [`buzz-server`](return-44.txt). What should you check before another
   attempt? After [`buzz-server status scout`](status-44.txt), can you
   tell whether scout can reply in Buzz?

## Compare the renderers

The transcripts above define the output we expect. To catch differences
outside those examples, run `python3 -B -m testdata.parity` from the
repository root with Go on your path. CI runs the same comparison.

[The generator](parity.py) varies widths, terminal settings and text,
including combining marks, blank fields and control characters. It uses
a fixed seed and sends the same cases to [Go](parity.go) and Python.
On a difference, it prints the input and both versions of the report,
answer and prompt. Check the intended behavior before changing either
renderer. Agreement alone can't tell you whether both got it right.
