"""Run an exporter's real --check once for a fixture test class."""
import json
import runpy
import sys
from unittest.mock import patch


def checked_fixture(exporter):
    # Run the pinned source as a script, leaving the imported module intact
    # for tests that instrument or corrupt independent builds.
    path = exporter.__file__
    print(f"Checking {path} --check", flush=True)
    with patch.object(sys, "argv", [path, "--check"]):
        result = runpy.run_path(path, run_name="__main__")
    if "d" in result:
        return result["d"]
    # These three CLIs discard the return value after comparing normalized
    # bytes. Their tests use the just-verified portable representation.
    if exporter.__name__ in {
        "export_occupied_planet_fixture",
        "export_occupied_report_fixture",
        "export_occupied_records_fixture",
    }:
        return json.loads(exporter.FIXTURE.read_text())
    raise RuntimeError(f"{path} did not return its verified fixture")
