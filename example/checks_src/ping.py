"""Check host reachability using the platform ping command."""

import platform
import subprocess

from tallyscore import CheckResult, error, fail, passed


def run(data: dict) -> CheckResult:
    host = data["host"]
    command = ["ping", "-n" if platform.system() == "Windows" else "-c", "1", host]

    try:
        result = subprocess.run(command, capture_output=True, text=True, timeout=4, check=False)
    except (OSError, subprocess.TimeoutExpired) as exc:
        return error("Could not run ping", reason=str(exc))

    if result.returncode == 0:
        return passed("Host responded to ping", host=host)
    return fail("Host did not respond to ping", host=host)
