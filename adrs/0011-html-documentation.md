# ADR 0011 — Build HTML documentation with Zensical

Status — Accepted

Date — 2026-12-13

## Context

The specification, design records, compiler guides and examples live
beside their related code. Readers need a searchable site with working
cross-references. Contributors need to keep reading those files on GitHub.

## Options

- Maintain a separate documentation tree. Copies can diverge from the
  specification and tested examples.
- Publish Markdown directly with the default Pages build. This leaves
  navigation, search and link validation to additional tooling.
- Material for MkDocs built the site successfully, but its maintainers
  [moved it into maintenance mode](https://squidfunk.github.io/mkdocs-material/contributing/).
- Zensical provides search and navigation over the same Markdown and
  supports a strict build with a native TOML configuration.

## Decision

Use [Zensical](https://zensical.org/) to build the HTML site.
Keep navigation in [the site configuration](../zensical.toml) and pin the
build tools in [the documentation requirements](../tools/docs-requirements.txt).
The [builder](../tools/build_docs.py) stages Markdown, renders runnable
sources as code and links implementation files back to GitHub. Keep
generated HTML out of version control.

Build after the bootstrap suite on pull requests and pushes to `main`.
Only a push to `main` can deploy the resulting artifact through GitHub Pages.
The deployment job alone needs Pages write access and an identity token.

## Consequences

Contributors can check links and render the site locally with Python.
Building the compiler needs no documentation dependencies. A broken
example or a strict build failure prevents a new deployment.

## References

- [Build and publish the site](../CONTRIBUTING.md#build-the-documentation)
- [Test every runnable example](0010-tested-examples.md)
- [GitHub Pages workflows](https://docs.github.com/en/pages/getting-started-with-github-pages/using-custom-workflows-with-github-pages)
