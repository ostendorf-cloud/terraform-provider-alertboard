# SPDX-License-Identifier: Apache-2.0
import json
import os
import re
import tempfile
import unittest
from pathlib import Path
from unittest.mock import patch

from scripts import affected_checks


class AffectedChecksTest(unittest.TestCase):
    def test_workflow_matches_map_and_uses_failure_fallback(self) -> None:
        root = affected_checks.ROOT
        workflow = (root / ".github/workflows/check.yaml").read_text(encoding="utf-8")
        jobs = re.split(r"^  ([\w-]+):\s*$", workflow, flags=re.MULTILINE)
        conditional = {
            name: body.splitlines()
            for name, body in zip(jobs[1::2], jobs[2::2], strict=True)
            if "needs: affected" in body or "needs.affected" in body
        }
        checks = affected_checks.load_map(root)
        self.assertEqual(set(conditional), set(checks) - {affected_checks.ALWAYS})
        self.assertEqual(set(conditional), affected_checks.REQUIRED_JOBS)
        for name, lines in conditional.items():
            with self.subTest(job=name):
                self.assertIn("    needs: affected", lines)
                self.assertIn(
                    "    if: always() && (needs.affected.result != 'success' || "
                    f"contains(fromJSON(needs.affected.outputs.checks), '{name}'))",
                    lines,
                )

    def test_missing_job_fails_selection(self) -> None:
        checks = affected_checks.load_map(affected_checks.ROOT)
        for name in affected_checks.REQUIRED_JOBS:
            with self.subTest(job=name), tempfile.TemporaryDirectory() as directory:
                root = Path(directory)
                mapping = root / ".github/affected-checks.json"
                mapping.parent.mkdir()
                incomplete = checks.copy()
                del incomplete[name]
                mapping.write_text(json.dumps(incomplete), encoding="utf-8")
                output = root / "output"
                with patch.dict(os.environ, GITHUB_OUTPUT=str(output)):
                    self.assertEqual(affected_checks.main(["--event", "push"], root), 1)
                    self.assertFalse(output.exists())
