"""Print a new help entry and a sample result for a fictional backup tool."""

import sys

from shared_cli import Check, Command, Field, NextStep, Renderer, Result, Section


history = Command("shelf history notes", "Find an earlier copy")
check = Command("shelf check notes", "Check a backup before restoring it")

help_section = Section(title="Backups", commands=[history, check])
result = Section(
    title="Latest backup of notes",
    fields=[Field("Host", "cedar")],
    checks=[
        Check("File list", Result.PASSED),
        Check("File contents", Result.UNVERIFIED,
              "I couldn't open the saved files. The backup may be incomplete."),
    ],
    steps=[NextStep("Find a verified copy", literal=history.text)],
)

view = Renderer(width=44)
sys.stdout.write(view.render(help_section, result))
