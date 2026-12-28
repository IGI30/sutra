# Sutra for Python

**Experimental. There is nothing to use here yet.** This is where the Python SDK for [Sutra](https://github.com/debrajrout/sutra) is being built. It is not on PyPI.

The plan and the open pieces are in [issue #277](https://github.com/debrajrout/sutra/issues/277).

## Work on it

You need [uv](https://docs.astral.sh/uv/getting-started/installation/). It installs Python and the tools for you. From this folder, run:

```sh
uv run check.py
```

That runs every check CI runs: format, lint, types, tests, and a build that is installed in a clean environment. To fix the style first, run `uv run check.py --fix`.

To try the oldest Python we support:

```sh
uv run --isolated --python 3.11 check.py
```

While you work, `uv run pytest` runs only the tests.

## Rules

- Python 3.11 and newer.
- Everything has type hints. `mypy` runs in strict mode.
- Add a dependency only when the standard library can't do the job, and say why in the pull request.
- Change `uv.lock` with `uv lock` or `uv add`, and commit it.

## Tools

| Tool | Why |
| --- | --- |
| [uv](https://docs.astral.sh/uv/) | One tool for Python versions, dependencies and builds, with a lock file |
| [ruff](https://docs.astral.sh/ruff/) | Format and lint in one fast tool |
| [mypy](https://mypy.readthedocs.io/) | Strict type checks, installed like any other Python package |
| [pytest](https://docs.pytest.org/) | Tests |
