# Contributing

## Set up pre-commit

Install [pre-commit](https://pre-commit.com/#installation) and the
[dprint CLI](https://dprint.dev/install/) (tested with 0.66.3). Run
`pre-commit install` once per clone.

The Markdown hook runs `dprint fmt` on staged Markdown files. On first use, dprint
downloads the Markdown plugin pinned in [dprint.json](dprint.json).
If the hook reformats a file, review the changes, stage them and retry
the commit.

The workflow hook checks filenames in `.github/workflows/`. Lowercase the
top-level `name`, replace each run of non-alphanumeric characters (including
underscores) with a single `_`, and append `.yml` or `.yaml`. For example,
`Pre-commit` becomes `pre_commit.yml`, and both `Build & Test` and
`Build__Test` become `build_test.yml`.

Run `pre-commit run --all-files` to check the entire repository.

## Capture an idea

Add an unnumbered Markdown file named for the topic in the relevant subdirectory of `ideas/` and link it
from the [ideas index](ideas/index.md). A question and an example are enough.
Competing designs can coexist. Ideas have no required template, approval
process or deadline.

When a specific choice is ready for discussion, open an RFC for language
behavior or an ADR for implementation choices. Link the note and the new
record to each other. Keep the note for alternatives and research.

## Propose a language feature

1. Copy the [RFC template](rfcs/0000-template.md) to the next available
   four-digit number and a short descriptive name in `rfcs/`.
2. Open a PR for discussion. Include valid and invalid examples, expected
   behavior, alternatives and any effect on bootstrapping.
3. Record the review outcome in the RFC. Drafts may be merged for discussion.
   Only an explicit acceptance decision makes a proposal part of the design.
4. For an accepted change, update the specification and add tests for the
   agreed behavior. Link both from the RFC.
5. Implement the change in the relevant compiler, verify the tests and
   update examples and guides. Mark the RFC implemented and link the PR.

## Record an engineering decision

Use the [ADR template](adrs/0000-template.md) for consequential choices such
as the bootstrap toolchain or backend. Follow the same numbering convention
within `adrs/`. If a choice changes, link the old and new records so readers
can follow the reasoning.

Routine fixes, refactoring and documentation edits can go straight to a PR.
For a bug fix, include a regression test when applicable.

For compiler and standard library changes, follow [ADR 0009](adrs/0009-shared-core-tests.md).
[Choose the shared fixtures](tests/README.md#choose-the-test-suite) that
exercise the behavior and run the affected stages and CLI conformance suite.

## Maintain the indexes

When adding a document or changing its status, title or relationships, update
the [ideas index](ideas/index.md), [RFC index](rfcs/index.md), [ADR index](adrs/index.md) or
[specification index](spec/index.md) in the same PR as applicable. Include
searchable topic names and link related entries across indexes. Keep numbered records in numerical order.

## Add a runnable example

Add a shared fixture under [tests/frontend/examples/](tests/frontend/examples/)
and follow the [example test guide](tests/README.md#test-every-example).
Link the program from the [examples guide](tests/frontend/examples/README.md).

## Build the documentation

From the repository root, use Python 3.11 or later to create an environment
outside the checkout and run the same strict Zensical build as CI.

```sh
env_dir=$(mktemp -d)
python3 -m venv "$env_dir"
"$env_dir/bin/python" -m pip install -r tools/docs-requirements.txt
"$env_dir/bin/python" tools/build_docs.py
```

The generated site starts at `site/index.html`. Edit the original Markdown
and [navigation](zensical.toml). The builder converts links to documentation
and example pages and points other repository links to GitHub.

The [documentation workflow](.github/workflows/documentation.yml) builds
after the compiler tests. Pull requests verify the build. Pushes to
`main` publish the artifact to [GitHub Pages](https://timo-42.github.io/useless-lang/).
Set the repository's Pages source to GitHub Actions when provisioning a
new deployment.
