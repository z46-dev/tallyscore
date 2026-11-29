"""Small authoring API for Tallyscore score checks."""

from .results import CheckResult, State, error, fail, passed, timeout, warn

__all__ = [
    "CheckResult",
    "State",
    "error",
    "fail",
    "passed",
    "timeout",
    "warn",
]
