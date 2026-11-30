import importlib.util
import sys
import tempfile
import unittest
from pathlib import Path
from unittest.mock import patch


REPO_ROOT = Path(__file__).resolve().parents[1]
SCRIPT = REPO_ROOT / "utilities/audit_project_lifecycle_across_tools/scripts/audit_landscape_status.py"
spec = importlib.util.spec_from_file_location("audit_landscape_status", SCRIPT)
audit = importlib.util.module_from_spec(spec)
spec.loader.exec_module(audit)
sys.path.insert(0, str(SCRIPT.parent))
import fetch_lfx_insights_health as insights
import generate_project_health as health


class HealthTests(unittest.TestCase):
    def test_tier_labels_remove_partial_scores(self):
        self.assertEqual(insights.normalize_health_tier("Concerning* (28/65)"), "Concerning - Partial")
        self.assertEqual(insights.normalize_health_tier("Fair* (41/65)"), "Fair - Partial")
        self.assertEqual(insights.normalize_health_tier("Healthy"), "Healthy")

    def test_health_rows_use_snapshot_tiers_and_pcc_slugs(self):
        pcc = {"categories": {"Graduated": [{"name": "Example Project", "slug": "example"}]}}
        health_map = {"example": ("Concerning* (28/65)", "28")}
        self.assertEqual(
            health.build_health_rows(pcc, health_map),
            [("Example Project", "graduated", "Concerning - Partial")],
        )

    def test_health_anomalies_include_low_and_missing_tiers(self):
        rows = [
            ("Excellent", "graduated", "Excellent"),
            ("Healthy", "incubating", "Healthy"),
            ("Fair", "sandbox", "Fair - Partial"),
            ("Concerning", "sandbox", "Concerning - Partial"),
            ("Critical", "graduated", "Critical"),
            ("Missing", "sandbox", ""),
            ("Unavailable", "incubating", "Unavailable"),
            ("Archived", "archived", "Archived"),
        ]
        with tempfile.TemporaryDirectory() as directory:
            output = Path(directory) / "health.md"
            health.write_health_report(rows, str(output))
            report = output.read_text(encoding="utf-8")
        anomalies = report.split("## Graduated")[0]
        self.assertLess(anomalies.index("## Anomalies - Graduated"), anomalies.index("## Anomalies - Incubating"))
        self.assertLess(anomalies.index("## Anomalies - Incubating"), anomalies.index("## Anomalies - Sandbox"))
        for name in ("Concerning", "Critical", "Missing", "Unavailable"):
            self.assertIn(f"| {name} |", anomalies)
        for name in ("Excellent", "Healthy", "Fair", "Archived"):
            self.assertNotIn(f"| {name} |", anomalies)
        self.assertNotIn("Health Score", report)

    def test_snapshot_stable_and_unchanged_on_fetch_failure(self):
        with tempfile.TemporaryDirectory() as directory:
            root = Path(directory)
            pcc = root / "pcc.yaml"
            output = root / "health.yaml"
            pcc.write_text("categories:\n  Graduated:\n    - name: Example\n      slug: example\n", encoding="utf-8")
            good = {"name": "Example", "pcc_slug": "example", "insights_slug_used": "example", "health_tier": "Fair", "error": None}
            with (
                patch.object(insights, "DATASOURCES_DIR", str(root)),
                patch.object(insights, "PCC_PATH", str(pcc)),
                patch.object(insights, "OUTPUT_PATH", str(output)),
                patch.object(insights.time, "sleep"),
                patch.object(sys, "argv", ["fetch_lfx_insights_health.py"]),
                patch.object(insights, "fetch_one", return_value=good) as fetch,
            ):
                insights.main()
                original = output.read_text(encoding="utf-8")
                insights.main()
                self.assertEqual(output.read_text(encoding="utf-8"), original)
                self.assertNotIn("overall_score", original)
                self.assertNotIn("generated_at", original)
                fetch.return_value = {"name": "Example", "error": "fetch_failed"}
                with self.assertRaises(SystemExit):
                    insights.main()
                self.assertEqual(output.read_text(encoding="utf-8"), original)

    def test_badge_fallback_does_not_hide_page_failure(self):
        with (
            patch.object(insights.time, "sleep"),
            patch.object(insights, "fetch_project_page_html_with_status", return_value=(None, 503)),
            patch.object(insights, "tier_from_badge_head", return_value=("Healthy", 302)),
        ):
            self.assertEqual(insights.fetch_one("Example", "example")["error"], "fetch_failed")

    def test_http_timeout_is_a_fetch_failure(self):
        with patch.object(insights.time, "sleep"):
            for page_status, badge_status, tier in ((408, 404, None), (408, 302, "Healthy"), (404, 408, None)):
                with self.subTest(page_status=page_status, badge_status=badge_status):
                    with (
                        patch.object(insights, "fetch_project_page_html_with_status", return_value=(None, page_status)),
                        patch.object(insights, "tier_from_badge_head", return_value=(tier, badge_status)),
                        patch.object(insights, "search_insights_slug_by_name", return_value=None),
                    ):
                        self.assertEqual(insights.fetch_one("Example", "example")["error"], "fetch_failed")

    def test_missing_project_is_not_a_transient_failure(self):
        with (
            patch.object(insights.time, "sleep"),
            patch.object(insights, "fetch_project_page_html_with_status", return_value=(None, 404)),
            patch.object(insights, "tier_from_badge_head", return_value=(None, 404)),
            patch.object(insights, "search_insights_slug_by_name", return_value=None),
        ):
            self.assertEqual(insights.fetch_one("Example", "example")["error"], "not_found")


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
                patch.object(audit, "load_lfx_health_map", side_effect=AssertionError("status audit read health snapshot")),
                patch.object(audit, "collect_pcc_expected_statuses", return_value=rows),
            ):
                audit.main()
            status_report = (root / "status.md").read_text(encoding="utf-8")
            full_report = (root / "all.md").read_text(encoding="utf-8")
            self.assertFalse((root / "health.md").exists())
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