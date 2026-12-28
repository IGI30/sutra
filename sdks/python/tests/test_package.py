import tomllib
from importlib.resources import files
from pathlib import Path

import sutra_workflow


def test_version_matches_the_project_file() -> None:
    project = tomllib.loads((Path(__file__).parents[1] / "pyproject.toml").read_text("utf-8"))
    assert sutra_workflow.__version__ == project["project"]["version"]


def test_type_hints_are_shipped() -> None:
    assert files(sutra_workflow).joinpath("py.typed").is_file()
