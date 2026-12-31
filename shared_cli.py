"""Line-oriented human output. Applications supply public text and own every action."""

from collections.abc import Callable, Sequence
from dataclasses import dataclass
from enum import Enum
import os
from typing import TextIO
import unicodedata


class Result(Enum):
    FAILED = "failed"
    UNVERIFIED = "unverified"
    PASSED = "passed"


class Answer(Enum):
    """Only YES is truthy. The application still checks permission and current state."""

    YES = "yes"
    NO = "no"
    NOT_ASKED = "not_asked"
    INTERRUPTED = "interrupted"

    def __bool__(self) -> bool:
        return self is Answer.YES


@dataclass(frozen=True)
class Field:
    label: str
    value: str


@dataclass(frozen=True)
class Command:
    """A complete, validated invocation, already quoted for the intended shell."""

    text: str
    description: str = ""


@dataclass(frozen=True)
class Check:
    name: str
    result: Result = Result.UNVERIFIED
    detail: str = ""


@dataclass(frozen=True)
class NextStep:
    title: str
    text: str = ""
    literal: str = ""


@dataclass(frozen=True)
class Section:
    title: str = ""
    fields: Sequence[Field] = ()
    text: Sequence[str] = ()
    commands: Sequence[Command] = ()
    checks: Sequence[Check] = ()
    steps: Sequence[NextStep] = ()

    def __post_init__(self):
        if isinstance(self.text, str):
            object.__setattr__(self, "text", (self.text,))


@dataclass(frozen=True)
class Question:
    """Describe the effect of declining in on_enter, e.g. 'leave scout stopped'."""

    review: Section
    prompt: str
    on_enter: str


def _read_answer(read_line: Callable[[], str | bytes]) -> Answer | None:
    """Only a typo on a complete line calls for another attempt."""
    try:
        line = read_line()
        if isinstance(line, bytes):
            line = line.decode("utf-8")
    except (KeyboardInterrupt, EOFError, StopIteration, OSError, ValueError):
        return Answer.INTERRUPTED
    if not isinstance(line, str) or not line.endswith("\n"):
        return Answer.INTERRUPTED
    answer = line[:-1].removesuffix("\r")
    if any(map(_unsafe, answer)):
        return Answer.INTERRUPTED
    if answer.isascii() and answer.lower() in ("y", "yes"):
        return Answer.YES
    if answer.lower() in ("", "n", "no"):
        return Answer.NO
    return None


def _unsafe(char: str) -> bool:
    return unicodedata.category(char) in {"Cc", "Cf", "Cs", "Zl", "Zp"}


def _visible(text: str) -> bool:
    # Hangul fillers, blank Braille and Egyptian blanks can occupy cells
    # without identifying a target. Preserve them in display text.
    blanks = "\u115f\u1160\u3164\uffa0\u2800\U00013441\U00013442"
    return any(not c.isspace() and not _unsafe(c) and _cells(c) > 0 and c not in blanks
               for c in text)


def _prose(text: str) -> str:
    return " ".join("".join("?" if _unsafe(c) else c for c in text).split())


def _literal(text: str) -> str:
    # Removing a control could turn the original into a different command.
    return "[unsafe value omitted]" if any(map(_unsafe, text)) else text


def _cells(char: str) -> int:
    if unicodedata.category(char) in {"Mn", "Me"}:
        return 0
    return 2 if unicodedata.east_asian_width(char) in {"W", "F"} else 1


def _width(text: str) -> int:
    return sum(map(_cells, text))


def _wrap(text: str, width: int) -> list[str]:
    lines = []
    line, used = "", 0
    for word in _prose(text).split():
        if line and used + 1 + _width(word) > width:
            lines.append(line)
            line, used = "", 0
        if line:
            line += " "
            used += 1
        for char in word:
            cells = _cells(char)
            if cells and line and used + cells > width:
                lines.append(line)
                line, used = "", 0
            line += char
            used += cells
    if line:
        lines.append(line)
    return lines


_CUES = {
    Result.FAILED: ("1;31", "×", "x"),
    Result.UNVERIFIED: ("1;33", "!", "!"),
    Result.PASSED: ("1;32", "✓", "+"),
}


@dataclass(frozen=True)
class Renderer:
    """Set terminal for the chosen output and interactive only for a live conversation."""

    width: int = 80
    terminal: bool = False
    ascii: bool = False
    interactive: bool = False

    def __post_init__(self):
        if self.width <= 0:
            object.__setattr__(self, "width", 80)

    def _cues(self) -> bool:
        return (self.terminal and "NO_COLOR" not in os.environ
                and os.getenv("TERM", "").lower() not in {"", "dumb", "unknown"})

    def _paint(self, text: str, tone: str) -> str:
        if tone and not self.ascii and self._cues():
            return f"\033[{tone}m{text}\033[0m"
        return text

    def _lines(self, text: str, indent: int = 0, tone: str = "") -> list[str]:
        indent = min(indent, self.width - 1)
        return [" " * indent + self._paint(line, tone)
                for line in _wrap(text, self.width - indent)]

    def _field(self, field: Field) -> list[str]:
        label = _prose(field.label) + ":"
        lines = _wrap(label + " " + field.value, self.width)
        if lines[0].startswith(label):
            lines[0] = self._paint(label, "1") + lines[0][len(label):]
        return lines

    def _commands(self, commands: Sequence[Command]) -> list[str]:
        rows = [(_literal(c.text), _prose(c.description)) for c in commands]
        column = max(_width(command) for command, _ in rows) + 3
        aligned = all(2 + column + _width(detail) <= self.width for _, detail in rows)
        lines = []
        for command, detail in rows:
            lines.append("  " + command)
            if detail and aligned:
                lines[-1] += " " * (column - _width(command)) + detail
            elif detail:
                lines.extend(self._lines(detail, 4))
        return lines

    def _checks(self, checks: Sequence[Check]) -> list[str]:
        groups = {result: [] for result in Result}
        for check in checks:
            result = check.result if isinstance(check.result, Result) else Result.UNVERIFIED
            groups[result].append(check)
        labels = {}
        fallback = self.ascii or os.getenv("TERM", "").lower().startswith(("linux", "vt"))
        for result, group in groups.items():
            if group:
                _, mark, plain = _CUES[result]
                prefix = (plain if fallback else mark) + " " if self._cues() else ""
                labels[result] = prefix + result.value.capitalize()
        totals = [f"{len(groups[r])} {r.value}" for r in labels]
        summary = ", ".join(totals)
        column = max(map(_width, labels.values())) + 2
        # Keep each count with its result in narrow terminals.
        if len(summary) <= self.width:
            lines = [summary]
        else:
            lines = [line for count in totals for line in self._lines(count)]
        separate = True
        for result, label in labels.items():
            tone = _CUES[result][0]
            for check in groups[result]:
                if separate:
                    lines.append("")
                name = _prose(check.name)
                if name and column + _width(name) <= self.width:
                    lines.append(self._paint(label, tone) + " " * (column - _width(label)) + name)
                else:
                    lines.extend(self._lines(label, tone=tone))
                    lines.extend(self._lines(name, 2))
                detail = self._lines(check.detail, 2)
                lines.extend(detail)
                separate = bool(detail)
        return lines

    def _section(self, section: Section) -> str:
        lines = self._lines(section.title, tone="1;36")
        for field in section.fields:
            lines.extend(self._field(field))
        for paragraph in section.text:
            lines.extend(self._lines(paragraph))
        if section.commands:
            lines.extend(self._commands(section.commands))
        if section.checks:
            lines.extend(self._checks(section.checks))
        for step in section.steps:
            block = self._lines(step.title, tone="1;36") + self._lines(step.text, 2)
            if step.literal:
                block.append("  " + _literal(step.literal))
            if lines and block:
                lines.append("")
            lines.extend(block)
        return "\n".join(lines)

    def render(self, *sections: Section) -> str:
        """Render human output with one final newline when there is content."""
        body = "\n\n".join(filter(None, map(self._section, sections)))
        return body + "\n" if body else ""

    def ask(self, question: Question, output: TextIO, read_line: Callable[[], str | bytes]) -> Answer:
        """Read a public yes/no answer with its original line ending, e.g. sys.stdin.buffer.readline."""
        if not (self.terminal and self.interactive):
            return Answer.NOT_ASKED
        review = question.review
        if not (_visible(question.prompt) and _visible(question.on_enter)
                and (_visible(review.title) or any(map(_visible, review.text))
                     or any(_visible(field.value) for field in review.fields))):
            return Answer.NOT_ASKED
        lead = self.render(review) + "\n" + "\n".join(self._lines(f"Press Enter to {question.on_enter}.")) + "\n"
        prefix = "? " if self._cues() else ""
        prompt = "\n".join(self._lines(prefix + question.prompt + " [y/N]", tone="1")) + " "
        try:
            while True:
                message = lead + prompt
                if output.write(message) != len(message):
                    return Answer.INTERRUPTED
                output.flush()
                answer = _read_answer(read_line)
                if answer is not None:
                    # Ctrl+C can leave the cursor beside a half-typed answer.
                    if output.write("\n") != 1:
                        return Answer.INTERRUPTED
                    output.flush()
                    return answer
                lead = "\n".join(self._lines("Enter y for yes or n for no.", 2, "1;33")) + "\n"
        except (KeyboardInterrupt, OSError, ValueError):
            return Answer.INTERRUPTED
