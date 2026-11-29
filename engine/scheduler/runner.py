"""Runner script for tallyscore checks."""

import contextlib, importlib.util, json, sys

with contextlib.redirect_stdout(sys.stderr):
    with open(0, encoding="utf-8") as input_file:
        data = json.load(input_file)

    spec = importlib.util.spec_from_file_location("tallyscore_check", sys.argv[1])
    if spec is None or spec.loader is None:
        raise RuntimeError("could not load check script")

    module = importlib.util.module_from_spec(spec)
    spec.loader.exec_module(module)
    result = module.run(data)
    state = result.state.value if hasattr(result.state, "value") else result.state
    output = {
        "state": state,
        "message": result.message,
        "details": result.details
    }

print(json.dumps(output))