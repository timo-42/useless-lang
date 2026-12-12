"""Check GitHub Actions filenames against their top-level workflow names."""

import sys
from pathlib import Path

import yaml


def check(path: Path) -> bool:
    try:
        # Keep scalars such as "on" and "yes" as strings.
        workflow = yaml.load(path.read_text(encoding="utf-8"), Loader=yaml.BaseLoader)
    except yaml.YAMLError as error:
        print(f"{path}: invalid YAML: {error}")
        return False

    name = workflow.get("name") if isinstance(workflow, dict) else None
    if not isinstance(name, str) or not name.strip():
        print(f"{path}: expected a nonempty top-level workflow name")
        return False

    stem = "".join(char.lower() if char.isalnum() else "." for char in name)
    expected = stem + path.suffix
    if path.name != expected:
        print(f"{path}: expected {expected} for workflow {name!r}")
        return False
    return True


if __name__ == "__main__":
    failures = [path for path in sys.argv[1:] if not check(Path(path))]
    sys.exit(bool(failures))
