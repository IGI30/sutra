"""Run every check that CI runs: uv run check.py (add --fix to fix the style first)."""

import subprocess
import sys
import tempfile
from pathlib import Path

ROOT = Path(__file__).parent

# Runs outside the project, against the installed package only.
SMOKE = """
import importlib.resources, pathlib, sys, sutra_workflow
where = pathlib.Path(sutra_workflow.__file__).resolve()
assert not where.is_relative_to(sys.argv[1]), f"imported the source, not the package: {where}"
assert importlib.resources.files(sutra_workflow).joinpath("py.typed").is_file()
print("installed", sutra_workflow.__version__)
"""


def run(name: str, *command: str, cwd: Path = ROOT) -> bool:
    print(f"\n== {name}", flush=True)
    return subprocess.run(command, cwd=cwd).returncode == 0


def check_package() -> bool:
    """Build the wheel and the source package, then import each one in a clean environment."""
    with tempfile.TemporaryDirectory() as tmp:
        if not run("build", "uv", "build", "--out-dir", tmp):
            return False
        packages = [*Path(tmp).glob("*.whl"), *Path(tmp).glob("*.tar.gz")]
        if len(packages) != 2:
            print(f"expected a wheel and a source package, found {packages}")
            return False
        clean = ("uv", "run", "--isolated", "--no-project", "--python", sys.executable)
        smoke = ("python", "-c", SMOKE, str(ROOT.resolve()))
        # A list, not a generator, so one bad package does not hide the other.
        return all(
            [
                run(
                    f"install {package.name}", *clean, "--with", str(package), *smoke, cwd=Path(tmp)
                )
                for package in packages
            ]
        )


def main() -> int:
    python = (sys.executable, "-m")
    if "--fix" in sys.argv[1:]:
        run("fix lint", *python, "ruff", "check", "--fix", ".")
        run("fix format", *python, "ruff", "format", ".")
    results = {
        "format": run("format", *python, "ruff", "format", "--check", "."),
        "lint": run("lint", *python, "ruff", "check", "."),
        "types": run("types", *python, "mypy"),
        "tests": run("tests", *python, "pytest", "-q"),
        "package": check_package(),
    }
    failed = [name for name, ok in results.items() if not ok]
    print(f"\nFailed: {', '.join(failed)}" if failed else "\nEverything passed.")
    return 1 if failed else 0


if __name__ == "__main__":
    sys.exit(main())
