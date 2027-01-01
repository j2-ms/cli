"""The same proposed operator conversations as the Go suite."""

from dataclasses import replace
from io import BytesIO, StringIO
import json
import os
from pathlib import Path
import subprocess
import sys
import tempfile
import unittest
from unittest.mock import Mock, patch

from shared_cli import Answer, Check, Command, Field, NextStep, Question, Renderer, Result, Section


DATA = Path(__file__).with_name("testdata")
CASES = json.loads((DATA / "examples.json").read_text(encoding="utf-8"))


def section(data):
    return Section(
        title=data.get("title", ""),
        fields=[Field(**row) for row in data.get("fields", [])],
        text=data.get("text", []),
        commands=[Command(**row) for row in data.get("commands", [])],
        checks=[Check(row["name"], Result(row["result"]), row.get("detail", ""))
                for row in data.get("checks", [])],
        steps=[NextStep(**row) for row in data.get("steps", [])],
    )


def question():
    q = CASES["question"]
    return Question(section(q["review"]), q["prompt"], q["onEnter"])


def example(name):
    return section(next(case["section"] for case in CASES["examples"] if case["name"] == name))


class Distribution(unittest.TestCase):
    def test_standalone_license(self):
        root = Path(__file__).parent
        with tempfile.TemporaryDirectory() as folder:
            (Path(folder) / "shared_cli.py").write_bytes((root / "shared_cli.py").read_bytes())
            # No checkout, site packages or docstrings available to the standalone module.
            license_text = subprocess.check_output(
                [sys.executable, "-I", "-S", "-OO", "-B", "-c",
                 "import runpy, sys\n"
                 "module = runpy.run_path('shared_cli.py')\n"
                 "sys.stdout.buffer.write(module['LICENSE_TEXT'].encode('utf-8'))"],
                cwd=folder,
            )
        self.assertEqual(license_text, (root / "LICENSE").read_bytes())


@patch.dict(os.environ, TERM="xterm", NO_COLOR="")
class Conversations(unittest.TestCase):
    def transcript(self, name, width, got):
        expected = (DATA / f"{name}-{width}.txt").read_text(encoding="utf-8")
        self.assertEqual(got, expected)

    def test_examples(self):
        for case in CASES["examples"]:
            for width in case["widths"]:
                for terminal in (False, True):
                    with self.subTest(name=case["name"], width=width, terminal=terminal):
                        renderer = Renderer(width=width, terminal=terminal)
                        self.transcript(case["name"], width, renderer.render(section(case["section"])))

    def test_answers(self):
        for case in CASES["answers"]:
            with self.subTest(case["name"]):
                width = case.get("width", 0)
                renderer = Renderer(width=width, terminal=True, interactive=True)
                out = StringIO()
                lines = iter(case["lines"])

                def read():
                    if case.get("interrupt"):
                        out.write("^C\n")
                        raise KeyboardInterrupt
                    line = next(lines, "")
                    if width:  # Simulate terminal echo only in the transcripts.
                        out.write(line)
                    return line

                answer = renderer.ask(question(), out, read)
                self.assertIs(answer, Answer(case["want"]))
                self.assertEqual(bool(answer), answer is Answer.YES)
                self.assertEqual(list(lines), [])
                if width:
                    # The example application knows no start was requested.
                    after = Section(text=CASES["after"][answer.value], steps=[NextStep(**CASES["resume"])])
                    seen = out.getvalue().replace("[y/N] \n", "[y/N]\n")
                    self.transcript(case["name"], width, seen + renderer.render(after))


@patch.dict(os.environ, TERM="xterm-256color", clear=True)
class Terminal(unittest.TestCase):
    def test_cues(self):
        report = example("mixed")
        plain = (DATA / "mixed-80.txt").read_text(encoding="utf-8")
        renderer = Renderer(terminal=True)
        color = renderer.render(report)
        for cue in ("1;36mChecks", "1;31m× Failed", "1;33m! Unverified", "1;32m✓ Passed"):
            self.assertIn(f"\033[{cue}\033[0m", color)
        ascii_text = replace(renderer, ascii=True).render(report)
        self.assertTrue(ascii_text.isascii())
        self.assertNotIn("\033", ascii_text)
        for mark in ("x Failed", "! Unverified", "+ Passed"):
            self.assertIn(mark, ascii_text)
        for term in ("linux", "vt100"):
            with patch.dict(os.environ, TERM=term):
                self.assertIn("+ Passed", renderer.render(report))
        for term in ("", "dumb", "unknown"):
            with patch.dict(os.environ, TERM=term):
                self.assertEqual(renderer.render(report), plain)
        with patch.dict(os.environ, NO_COLOR="1"):
            self.assertEqual(renderer.render(report), plain)

    def test_external_text_and_literals(self):
        data = CASES["external"]
        name, cmd, url = data["name"], data["command"], data["url"]
        report = Section(
            title=name, fields=[Field("Host", name)], text=name,
            commands=[Command(cmd, "Check access"), Command("bad\ncommand", name)],
            checks=[Check(name, detail=name)],
            steps=[NextStep(name, literal=url), NextStep("", literal="bad\033value")],
        )
        for width in (20, 44, 80):
            for terminal in (False, True):
                with self.subTest(width=width, terminal=terminal):
                    got = Renderer(width=width, terminal=terminal).render(report)
                    self.assertNotRegex(got, r"\x1b\[2J|[\r\a\u009b\u200b\u202e\u2028\u2029]")
                    self.assertEqual(got.count(data["display"]), 7)
                    for literal in (cmd, url):
                        self.assertIn(f"\n  {literal}\n", got)
                    self.assertNotIn("bad", got)
                    self.assertEqual(got.count("[unsafe value omitted]"), 2)

    def test_wrapping(self):
        got = Renderer(width=20).render(Section(text=["a" * 21, "界" * 11, "e\u0301" * 20]))
        self.assertEqual(got, "a" * 20 + "\na\n" + "界" * 10 + "\n界\n" + "e\u0301" * 20 + "\n")

    def test_missing_evidence(self):
        renderer = Renderer()
        self.assertEqual(renderer.render(Section()), "")
        report = Section(checks=[Check("File list", result="pending")])
        self.assertEqual(renderer.render(report), "1 unverified\n\nUnverified  File list\n")

    def test_pipe_does_not_prompt(self):
        read_fd, write_fd = os.pipe()
        with os.fdopen(read_fd, "rb") as reader:
            with os.fdopen(write_fd, "w", encoding="utf-8", newline="\n") as out:
                renderer = Renderer(width=44, terminal=out.isatty(), interactive=True)
                out.write(renderer.render(example("help")))
                self.assertIs(renderer.ask(question(), out, self.fail), Answer.NOT_ASKED)
            self.assertEqual(reader.read(), (DATA / "help-44.txt").read_bytes())

    def test_no_unattended_or_blank_question(self):
        q = question()

        def skipped(r, choice):
            out = StringIO()
            self.assertIs(r.ask(choice, out, self.fail), Answer.NOT_ASKED)
            self.assertEqual(out.getvalue(), "")

        skipped(Renderer(), q)
        skipped(Renderer(terminal=True), q)
        renderer = Renderer(terminal=True, interactive=True)
        for blank in CASES["blankText"]:
            with self.subTest(text=ascii(blank)):
                skipped(renderer, replace(q, prompt=blank))
                skipped(renderer, replace(q, on_enter=blank))
                for review in (Section(title=blank), Section(text=blank),
                               Section(fields=[Field("Host", blank)])):
                    skipped(renderer, replace(q, review=review))

    def test_visible_name_keeps_fillers(self):
        name = CASES["external"]["visibleName"]
        q = replace(question(), review=Section(fields=[Field("Host", name)]))
        out = StringIO()
        renderer = Renderer(terminal=True, interactive=True)
        self.assertIs(renderer.ask(q, out, lambda: "yes\n"), Answer.YES)
        self.assertIn(name, out.getvalue())

    def test_disconnect(self):
        renderer = Renderer(terminal=True, interactive=True)
        out = Mock()
        out.write.return_value = 1
        self.assertIs(renderer.ask(question(), out, self.fail), Answer.INTERRUPTED)
        out.write.side_effect = len
        out.flush.side_effect = BrokenPipeError
        self.assertIs(renderer.ask(question(), out, self.fail), Answer.INTERRUPTED)
        for exc in (EOFError, BrokenPipeError, KeyboardInterrupt):
            self.assertIs(renderer.ask(question(), StringIO(), Mock(side_effect=exc)), Answer.INTERRUPTED)
        for raw, expected in ((b"yes\r", Answer.INTERRUPTED), (b"yes\r\n", Answer.YES),
                              (b"y\xff\n", Answer.INTERRUPTED)):
            self.assertIs(renderer.ask(question(), StringIO(), BytesIO(raw).readline), expected)

    def test_interrupted_mid_line(self):
        renderer = Renderer(terminal=True, interactive=True)
        out = StringIO()

        def interrupt():
            out.write("y")  # No newline from the terminal on Ctrl+C.
            raise KeyboardInterrupt

        def disconnect():
            out.close()
            return "yes\n"

        self.assertIs(renderer.ask(question(), out, interrupt), Answer.INTERRUPTED)
        self.assertTrue(out.getvalue().endswith("y\n"))
        self.assertIs(renderer.ask(question(), out, disconnect), Answer.INTERRUPTED)

    def test_prompt_visible_before_read_and_no_echo(self):
        renderer = Renderer(width=44, terminal=True, interactive=True)
        out = StringIO()
        lines = StringIO("unrecognized\nn\n")

        def read():
            self.assertTrue(out.getvalue().endswith("[y/N]\033[0m "))
            self.assertIn("\033[1m? ", out.getvalue())
            return lines.readline()

        self.assertIs(renderer.ask(question(), out, read), Answer.NO)
        self.assertNotIn("unrecognized", out.getvalue())
        self.assertEqual(out.getvalue().count("Press Enter"), 1)
        self.assertEqual(out.getvalue().count("[y/N]"), 2)
