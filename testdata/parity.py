"""Compare Go and Python on the same reproducible inputs, including styled output."""

from io import StringIO
from itertools import product
import json
import os
from random import Random
import subprocess

from shared_cli import Renderer
from test_shared_cli import CASES, question, section


# Include very small windows and the transition from stacked to aligned help.
WIDTHS = (1, 2, 3, 4, 5, 8, 10, 12, 14, 17, 18, 19, 20, 22, 24, 28, 30, 33, 38,
          39, 40, 41, 42, 43, 44, 45, 48, 52, 57, 58, 59, 60, 68, 72, 79, 80, 81, 90, 120)
# TERM, presence of NO_COLOR, terminal output, ASCII cues
MODES = (("xterm", False, True, False), ("vt100", False, True, False),
         ("xterm", True, True, False), ("xterm", False, False, False),
         ("xterm", False, True, True), ("dumb", False, True, False))


def cases():
    for entry, width, mode in product(CASES["examples"], WIDTHS, MODES):
        yield entry["section"], width, mode

    random = Random(332211)
    for tokens in (
        ("abc", "long-text-with-hyphens", "e\u0301", "地名", "ماء", "tąką", "?word",
         "x\u00a0x", "OK", "two  words", "🌲", "港口"),
        (" ", "", "", "   ", "a ", " b", "\t", "x"),
        ("\u0301", "🌤", "☀", "👉🏿", "❌", "⏰", "👨\u200d👩", "이곳", "✋", "📍", "∑", "₿"),
        ("a\x1b[2J", "\r\n", "\u200b", "=‡€", "\u2066", "three\u2028items"),
    ):
        def text():
            return " ".join(random.choices(tokens, k=random.randrange(1, 4)))

        for _ in range(1050):
            width = random.choice(WIDTHS)
            report = dict(title=text(), text=[text()], fields=[dict(label=text(), value=text())],
                          commands=[dict(text=text(), description=text())],
                          checks=[dict(name=text(), result="passed", detail=text())],
                          steps=[dict(title=text(), text=text(), literal=text())])
            yield report, width, random.choice(MODES)


def main():
    batch = []
    for report, width, (term, no_color, terminal, ascii_only) in cases():
        options = dict(width=width, terminal=terminal, ascii=ascii_only, interactive=True)
        batch.append(dict(term=term, noColor=no_color, renderer=options, section=report))
    result = subprocess.run(
        ["go", "run", "./testdata/parity.go"], check=True, timeout=90,
        input=json.dumps(dict(question=CASES["question"], cases=batch)),
        stdout=subprocess.PIPE, encoding="utf-8",
    )
    choice = question()
    for index, (case, row) in enumerate(zip(batch, result.stdout.splitlines(), strict=True), 1):
        os.environ["TERM"] = case["term"]
        if case["noColor"]:
            os.environ["NO_COLOR"] = ""
        else:
            os.environ.pop("NO_COLOR", None)
        renderer = Renderer(**case["renderer"])
        prompt = StringIO()
        answer = renderer.ask(choice, prompt, StringIO("n\n").readline)
        python = [renderer.render(section(case["section"])), answer.value, prompt.getvalue()]
        go = json.loads(row)
        if go != python:
            raise SystemExit(f"Case {index} {case!a}\nGo {go!a}\nPython {python!a}")
    print(f"Go and Python agreed on {len(batch)} cases.")


if __name__ == "__main__":
    main()
