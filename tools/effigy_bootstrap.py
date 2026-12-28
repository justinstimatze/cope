"""Locate an effigy checkout and put it on sys.path.

run_postproc.py needs a path from $EFFIGY_PATH or a sibling checkout, that path
importable, and an error message naming what to clone when it isn't there.

effigy owns the .effigy grammar:
https://github.com/justinstimatze/effigy
"""

import os
import sys

# A sibling checkout.
DEFAULT_EFFIGY_PATH = "../effigy"


def require_effigy(script):
    """Make effigy importable, or exit with instructions.

    script is the tools/ filename to quote in the error, so the suggested
    command line is the one the reader just ran.
    """
    path = os.environ.get("EFFIGY_PATH", DEFAULT_EFFIGY_PATH)
    sys.path.insert(0, path)
    try:
        import effigy.parser  # noqa: F401
    except ImportError:
        sys.exit(
            f"error: no effigy checkout at {path}\n"
            "clone https://github.com/justinstimatze/effigy and point EFFIGY_PATH at it:\n"
            f"  EFFIGY_PATH=/path/to/effigy python3 tools/{script} ..."
        )
    return path
