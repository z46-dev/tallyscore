"""Check host's uptime is greater than one second using time.monotinic()."""

import time

from tallyscore import CheckResult, error, fail, passed

def run(data: dict) -> CheckResult:
    uptime = time.monotonic()

    if uptime > 1:
        return passed("Uptime is greater than one second", uptime=uptime)
    return fail("Uptime is not greater than one second", uptime=uptime)
