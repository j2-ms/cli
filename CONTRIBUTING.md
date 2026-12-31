# Contributing to j2-ms CLI

To **use a component**, start with the [component guide](USAGE.md).
To **change one**, follow the [engineering principles](https://github.com/j2-ms/handbook/blob/main/PRINCIPLES.md)
and [CLI guidance](https://github.com/j2-ms/handbook/blob/main/experiences/cli.md)
when planning, implementing and reviewing your change.

## Start with a conversation

Try the [example command](README.md#try-a-command). Use fictional data
to show where someone gets stuck. What happens in a narrow
terminal, after a mistake or when they return to saved work?

Check whether the existing components can express the result. If another
CLI could use the same behavior, [propose a shared component](https://github.com/j2-ms/cli/issues)
with a short transcript. Keep product decisions, permissions, private
input, machine output and exit codes in the application.

## Change both implementations

1. Add a case to the [shared inputs](testdata/examples.json) and review
   the expected [plain transcripts](testdata/README.md) before coding.
   To check what someone sees during a confirmation, set `width` on the
   answer case and add a matching transcript such as
   [decline-44.txt](testdata/decline-44.txt). Without a width the tests
   skip the transcript comparison.
2. Update the Go [renderer](render.go), [text handling](text.go) or
   [questions](question.go) and the [Python module](shared_cli.py).
   Keep Python usable with the standard library alone.
3. [Run both suites](README.md#run-both-suites) and
   [compare the renderers](testdata/README.md#compare-the-renderers).
   Check the actual output against the task, including plain text and pipes.
4. Document new behavior in [USAGE.md](USAGE.md). If a change affects
   [how products ship the library](USAGE.md#ship-a-reviewed-revision),
   follow the [installed software guide](https://github.com/j2-ms/handbook/blob/main/experiences/installed-software.md)
   and check upgrades from a previously pinned revision.

Open a pull request for independent review. Include the before and after
output, compatibility impact, checks you ran and what remains unverified.
Each product chooses when to update its dependency.
