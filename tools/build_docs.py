"""Stage the repository's Markdown and runnable examples for a strict Zensical build."""

import os
import re
import subprocess
import sys
import tempfile
import tomllib
from pathlib import Path

ROOT = Path(__file__).resolve().parents[1]
CONFIG = ROOT / "zensical.toml"


def page_name(path: Path) -> Path:
    if path.name == "README.md":
        # The records directories have both a guide and a topic index.
        return path.with_name(
            "guide.md" if (ROOT / path).with_name("index.md").exists() else "index.md"
        )
    if path.suffix == ".ul":
        return path.with_suffix(".ul.md")
    return path


def rewrite_links(text: str, path: Path, names: dict[Path, Path], repo: str) -> str:
    dest = names[path]

    def link(match: re.Match) -> str:
        href = match[1]
        if href.startswith(("#", "https:", "http:", "mailto:")):
            return match[0]
        filename, sep, anchor = href.partition("#")
        target = Path(os.path.normpath(path.parent / filename))
        source = ROOT / target
        if source.is_dir():
            for index in ("index.md", "README.md"):
                if target / index in names:
                    target = target / index
                    break
        if target in names:
            url = Path(os.path.relpath(names[target], dest.parent)).as_posix()
        elif source.exists() and target.suffix != ".md":
            kind = "tree" if source.is_dir() else "blob"
            url = f"{repo}/{kind}/main/{target.as_posix()}"
        else:
            raise ValueError(f"{path}: missing link {href}")
        return f"]({url}{sep}{anchor})"

    # Leave examples of source syntax and inline code untouched.
    parts = re.split(r"(```.*?```|`[^`\n]*`)", text, flags=re.DOTALL)
    for i in range(0, len(parts), 2):
        parts[i] = re.sub(r"\]\(([^)\n]+)\)", link, parts[i])
    return "".join(parts)


def stage(directory: Path, repo: str) -> None:
    pages = [Path(name) for name in ("README.md", "CONTRIBUTING.md", "ROADMAP.md")]
    for folder in ("docs", "examples", "spec", "rfcs", "adrs", "ideas", "tests", "src"):
        pages.extend(path.relative_to(ROOT) for path in (ROOT / folder).rglob("*.md"))
    examples = sorted(
        path.relative_to(ROOT) for path in (ROOT / "examples").rglob("*.ul")
    )
    pages.extend(examples)
    names = {path: page_name(path) for path in pages}

    for path, dest in names.items():
        text = (ROOT / path).read_text(encoding="utf-8")
        if path.suffix == ".ul":
            text = f"# {path.as_posix()}\n\n```text\n{text.rstrip()}\n```\n"
        else:
            text = rewrite_links(text, path, names, repo)
        output = directory / dest
        output.parent.mkdir(parents=True, exist_ok=True)
        output.write_text(text, encoding="utf-8")


if __name__ == "__main__":
    with tempfile.TemporaryDirectory(dir=ROOT) as tmp:
        work = Path(tmp)
        config = CONFIG.read_text(encoding="utf-8")
        stage(work / "docs", tomllib.loads(config)["project"]["repo_url"])
        (work / CONFIG.name).write_text(config, encoding="utf-8")
        subprocess.run(
            [sys.executable, "-m", "zensical", "build", "--strict"],
            cwd=work,
            check=True,
        )
        # Replace the previous output only after a successful clean build.
        site = ROOT / "site"
        if site.exists():
            site.rename(work / "previous")
        (work / "site").rename(site)
