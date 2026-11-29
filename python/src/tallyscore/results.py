"""Result types and convenience constructors for checks."""

from dataclasses import dataclass, field
from enum import Enum
from typing import Any


class State(str, Enum):
    PASS = "pass"
    WARN = "warn"
    FAIL = "fail"
    ERROR = "error"
    TIMEOUT = "timeout"


@dataclass(frozen=True)
class CheckResult:
    state: State
    message: str = ""
    details: dict[str, Any] = field(default_factory=dict)


def passed(message: str = "", **details: Any) -> CheckResult:
    return CheckResult(State.PASS, message, details)


def warn(message: str, **details: Any) -> CheckResult:
    return CheckResult(State.WARN, message, details)


def fail(message: str, **details: Any) -> CheckResult:
    return CheckResult(State.FAIL, message, details)


def error(message: str, **details: Any) -> CheckResult:
    return CheckResult(State.ERROR, message, details)


def timeout(message: str = "Check timed out", **details: Any) -> CheckResult:
    return CheckResult(State.TIMEOUT, message, details)
