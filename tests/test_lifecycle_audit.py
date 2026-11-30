import importlib.util
import tempfile
import unittest
from pathlib import Path
from unittest.mock import patch


REPO_ROOT = Path(__file__).resolve().parents[1]
SCRIPT = REPO_ROOT / "utilities/audit_project_lifecycle_across_tools/scripts/audit_landscape_status.py"
spec = importlib.util.spec_from_file_location("audit_landscape_status", SCRIPT)
audit = importlib.util.module_from_spec(spec)
spec.loader.exec_module(audit)


class MaintainerStatusTests(unittest.TestCase):
    def test_kubernetes_steering_alias_is_specific(self):
        unrelated = [{"Lifecycle": "Sandbox", "Project": "Kubernetes AI Toolchain Operator (KAITO)"}]
        self.assertNotIn("kubernetes", audit.build_foundation_status_map(unrelated))
        statuses = audit.build_foundation_status_map(
            unrelated + [{"Lifecycle": "Graduated", "Project": "Kubernetes steering"}]
        )
        self.assertEqual(statuses["kubernetes"], "graduated")
        self.assertEqual(statuses["kubernetes steering"], "graduated")

    def test_grouped_csv_and_invalid_header(self):
        with tempfile.TemporaryDirectory() as directory:
            source = Path(directory) / "maintainers.csv"
            source.write_text(
                'Lifecycle,Project,Maintainer Name,Company\n'
                'Graduated,Example Project,Alice,"Example, Inc."\n'
                ',,Bob,Other\n'
                'Sandbox,Other Project,Carol,Other\n',
                encoding="utf-8",
            )
            with patch.object(audit, "MAINTAINERS_SRC_PATH", str(source)):
                statuses = audit.build_foundation_status_map(audit.download_foundation_maintainers_csv())
                self.assertEqual(statuses["example"], "graduated")
                self.assertEqual(statuses["other"], "sandbox")
                source.write_text("wrong,header\na,b\n", encoding="utf-8")
                with self.assertRaises(ValueError):
                    audit.download_foundation_maintainers_csv()

    def test_reports_flag_missing_and_mismatched_maintainer_status(self):
        with tempfile.TemporaryDirectory() as directory:
            root = Path(directory)
            source = root / "maintainers.csv"
            source.write_text(
                "Lifecycle,Project\nGraduated,Matching\nSandbox,Mismatched\nGraduated,Kubernetes steering\n",
                encoding="utf-8",
            )
            rows = [(name, name.lower(), "graduated") for name in ("Matching", "Mismatched", "Missing", "Kubernetes")]
            statuses = {name.lower(): "graduated" for name, _, _ in rows}
            slugs = {name.lower(): slug for name, slug, _ in rows}
            with (
                patch.object(audit, "MAINTAINERS_SRC_PATH", str(source)),
                patch.object(audit, "AUDIT_OUTPUT_PATH", str(root / "status.md")),
                patch.object(audit, "ALL_AUDIT_OUTPUT_PATH", str(root / "all.md")),
                patch.object(audit, "PROJECT_HEALTH_OUTPUT_PATH", str(root / "health.md")),
                patch.object(audit, "load_pcc_yaml", return_value={}),
                patch.object(audit, "download_landscape_yaml", return_value={}),
                patch.object(audit, "download_clomonitor_yaml", return_value=[]),
                patch.object(audit, "download_devstats_html", return_value=""),
                patch.object(audit, "download_artwork_readme", return_value=""),
                patch.object(audit, "build_landscape_status_map", return_value=statuses),
                patch.object(audit, "build_landscape_slug_map", return_value=slugs),
                patch.object(audit, "build_clomonitor_status_map", return_value=statuses),
                patch.object(audit, "build_devstats_status_map", return_value=statuses),
                patch.object(audit, "build_artwork_status_map", return_value=statuses),
                patch.object(audit, "load_lfx_health_map", return_value=({}, None)),
                patch.object(audit, "collect_pcc_expected_statuses", return_value=rows),
            ):
                audit.main()
            status_report = (root / "status.md").read_text(encoding="utf-8")
            full_report = (root / "all.md").read_text(encoding="utf-8")
            anomalies = full_report.split("## Graduated")[0]
            for report in (status_report, anomalies):
                self.assertIn("project-maintainers-.project.csv", report)
                self.assertIn("| Mismatched | mismatched | mismatched | graduated | graduated | graduated | sandbox |", report)
                self.assertIn("| Missing | missing | missing | graduated | graduated | graduated | - |", report)
                self.assertNotIn("| Matching |", report)
                self.assertNotIn("| Kubernetes |", report)
            self.assertIn("| Matching | matching | matching | graduated | graduated | graduated | graduated |", full_report)
            self.assertIn("| Kubernetes | kubernetes | kubernetes | graduated | graduated | graduated | graduated |", full_report)


if __name__ == "__main__":
    unittest.main()