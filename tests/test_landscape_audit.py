import importlib.util
import json
import sys
import tempfile
import unittest
from pathlib import Path
from unittest.mock import Mock, patch

import yaml


SCRIPT = Path(__file__).resolve().parents[1] / "utilities/audit_project_lifecycle_across_tools/scripts/landscape_source_diff.py"
spec = importlib.util.spec_from_file_location("landscape_source_diff", SCRIPT)
audit = importlib.util.module_from_spec(spec)
spec.loader.exec_module(audit)
fetch_spec = importlib.util.spec_from_file_location("fetch_pcc_projects", SCRIPT.parent / "fetch_pcc_projects.py")
fetch = importlib.util.module_from_spec(fetch_spec)
fetch_spec.loader.exec_module(fetch)


class GithubOrganizationTests(unittest.TestCase):
    def test_compare_all_clomonitor_owners_case_insensitively(self):
        result = audit.compare_github_orgs(
            "https://github.com/Example/project",
            "https://github.com/example/other",
            ["https://github.com/example/repo", "https://github.com/other/repo"],
        )
        self.assertEqual(result["pcc_owner"], "example")
        self.assertEqual(result["landscape_status"], "Match")
        self.assertEqual(result["clomonitor_owners"], ["example", "other"])
        self.assertEqual(result["clomonitor_status"], "Mismatch")

    def test_missing_and_non_github_urls_are_not_matches(self):
        result = audit.compare_github_orgs("https://example.com", "", ["https://example.org/repo"])
        self.assertIsNone(result["pcc_owner"])
        self.assertEqual(result["landscape_status"], "Missing")
        self.assertEqual(result["clomonitor_status"], "Not GitHub")
        result = audit.compare_github_orgs("https://example.com", "https://github.com/example/repo", [])
        self.assertEqual(result["landscape_status"], "PCC not comparable")
        self.assertEqual(result["clomonitor_status"], "Missing")

    def test_incomplete_clomonitor_urls_are_not_full_matches(self):
        for unavailable in ("", "https://gitlab.com/example/repo"):
            with self.subTest(unavailable=unavailable):
                result = audit.compare_github_orgs(
                    "https://github.com/example/main",
                    "https://github.com/example/main",
                    ["https://github.com/example/repo", unavailable],
                )
                self.assertEqual(result["clomonitor_status"], "Incomplete")
        result = audit.compare_github_orgs(
            "https://github.com/example/main", "", ["https://github.com/other/repo", ""]
        )
        self.assertEqual(result["clomonitor_status"], "Mismatch")


class LandscapeAuditTests(unittest.TestCase):
    def test_v2_fetch_resolves_cncf_parent_then_children(self):
        parent = {"uid": "cncf-uid", "name": "CNCF", "slug": "cncf"}
        child = {"uid": "argo-uid", "name": "Argo", "slug": "argo", "category": "Graduated", "stage": "Active", "repository_url": "https://github.com/argoproj/argoproj"}
        with patch.object(fetch, "query_resources", side_effect=[[parent], [child]]) as query:
            self.assertEqual(fetch.fetch_cnc_projects("dummy"), [child])
        self.assertEqual(query.call_args_list[0].args[1:], ("project", {"name": "cncf"}))
        self.assertEqual(query.call_args_list[1].args[1:], ("project", {"parent": "project:cncf-uid"}))

    def test_v2_normalize_status_and_fields(self):
        active = fetch.project_to_record({"name": "Argo", "slug": "argo", "category": "Graduated", "stage": "Active", "repository_url": "https://github.com/argoproj/argoproj"})
        archived = fetch.project_to_record({"name": "Old", "slug": "old", "category": "Archived", "stage": "Archived", "repository_url": "https://github.com/old/project"})
        disengaged = fetch.project_to_record({"name": "Stopped", "slug": "stopped", "category": "Sandbox", "stage": "Formation - Disengaged", "repository_url": ""})
        prospect = fetch.project_to_record({"name": "Future", "slug": "future", "category": "", "stage": "Prospect", "repository_url": ""})
        self.assertEqual(active["status"], "Active")
        self.assertEqual(active["category"], "Graduated")
        self.assertEqual(archived["status"], "Archived")
        self.assertEqual(disengaged["status"], "Formation - Disengaged")
        self.assertEqual(prospect["status"], "Prospect")

    def test_clomonitor_display_name_matches_when_slugs_differ(self):
        pcc = {"name": "AI Runway", "slug": "ai-runway"}
        clo = {"name": "airunway", "display_name": "AI Runway"}
        item = {"name": "AI Runway", "extra": {"lfx_slug": "ai-runway"}}
        matched_pcc, matched_clo, _ = audit.resolve_pcc_clo(
            item, {"ai-runway": pcc}, {"ai runway": pcc}, {"ai runway": clo, "airunway": clo}
        )
        self.assertIs(matched_pcc, pcc)
        self.assertIs(matched_clo, clo)

    def test_maturity_finding_uses_landscape_not_pcc(self):
        finding = audit.compare_field(
            "project (maturity)",
            "sandbox",
            "graduated",
            "graduated",
            audit.normalize_slug,
        )
        self.assertIsNotNone(finding)
        self.assertIn("Landscape ('sandbox') ≠ PCC ('graduated')", finding["message"])

        missing = audit.compare_field(
            "project (maturity)",
            "",
            "graduated",
            "graduated",
            audit.normalize_slug,
        )
        self.assertIsNotNone(missing)
        self.assertIn("Landscape missing", missing["message"])

    def test_summary_includes_secondary_repository_org_mismatch(self):
        result = audit.compare_github_orgs(
            "https://github.com/example/main", "https://github.com/example/main",
            ["https://github.com/example/main", "https://github.com/other/repo"],
        )
        row = {"name": "Example", "maturity": "sandbox", "matched_landscape": True,
               "matched_clomonitor": True, "github_orgs": result, "findings": []}
        text = audit.render_markdown({"projects": [row]})
        self.assertIn("**With findings or organization mismatches:** 1", text)
        self.assertIn("**With GitHub organization mismatches:** 1", text)

    def test_anomalies_are_top_and_grouped_by_lifecycle_and_project(self):
        def project(name, maturity, findings=None):
            orgs = {
                "pcc_owner": "example",
                "pcc_status": "Matchable",
                "landscape_owner": "example",
                "clomonitor_owners": ["example"],
                "landscape_status": "Match",
                "clomonitor_status": "Match",
            }
            return {"name": name, "maturity": maturity, "matched_landscape": True,
                    "matched_clomonitor": True, "github_orgs": orgs,
                    "findings": findings or []}

        report = audit.render_markdown({"projects": [
            project("Zulu", "graduated", [{"field": "repo_url", "message": "Repositories differ."}]),
            project("Alpha", "graduated", [{"field": "extra.accepted", "message": "Dates differ."}]),
            project("Beta", "sandbox", [{"field": "project (maturity)", "message": "Lifecycle differs."}]),
        ]})
        anomalies_index = report.index("## Anomalies")
        summary_index = report.index("## Summary")
        graduated_index = report.index("### Graduated")
        sandbox_index = report.index("### Sandbox")
        self.assertLess(anomalies_index, summary_index)
        self.assertLess(graduated_index, sandbox_index)
        self.assertLess(report.index("| Alpha |"), report.index("| Zulu |"))
        self.assertNotIn("## Differences (sorted by field)", report)

    def test_pcc_first_report_includes_missing_and_unmarked_projects(self):
        pcc = {"active_projects": [
            {"name": "Alpha", "slug": "alpha", "status": "Active", "category": "Graduated", "repository_url": "https://github.com/alpha/main"},
            {"name": "Beta", "slug": "beta", "status": "Active", "category": "Other", "repository_url": "https://github.com/beta/main"},
            {"name": "Gamma", "slug": "gamma", "status": "Active", "category": "Sandbox", "repository_url": "https://github.com/gamma/main"},
            {"name": "Delta", "slug": "delta", "status": "Active", "category": "Sandbox", "repository_url": "https://github.com/delta/main"},
            {"name": "Old", "slug": "old", "status": "Archived", "category": "Sandbox"},
            {"name": "TAG", "slug": "tag", "status": "Active", "category": "TAG"},
        ]}
        landscape = {"landscape": [{"name": "Category", "subcategories": [{"name": "Group", "items": [
            {"name": "Alpha", "repo_url": "https://github.com/alpha/other", "extra": {"lfx_slug": "alpha", "clomonitor_name": "alpha"}},
            {"name": "Delta", "repo_url": "https://github.com/vendor/delta"},
            {"name": "Delta", "repo_url": "https://github.com/delta/delta", "project": "sandbox", "extra": {"lfx_slug": "delta"}},
        ]}]}]}
        clo = [
            {"name": "alpha", "repositories": [{"url": "https://github.com/alpha/repo"}, {"url": "https://github.com/other/repo"}]},
            {"name": "beta", "repositories": [{"url": "https://github.com/beta/repo"}]},
            {"name": "delta", "repositories": [{"url": "https://github.com/delta/repo"}]},
        ]
        with tempfile.TemporaryDirectory() as directory:
            root = Path(directory)
            for name, value in (("pcc.yaml", pcc), ("landscape.yaml", landscape), ("clo.yaml", clo)):
                (root / name).write_text(yaml.safe_dump(value), encoding="utf-8")
            with (
                patch.object(audit, "PCC_PATH", str(root / "pcc.yaml")),
                patch.object(audit, "LANDSCAPE_PATH", str(root / "landscape.yaml")),
                patch.object(audit, "CLOMONITOR_PATH", str(root / "clo.yaml")),
                patch.object(audit, "urls_resolve_to_same_destination", return_value=False),
                patch.object(audit, "urls_resolve_to_same_github_org", return_value=False),
            ):
                report = audit.build_report()
        rows = {row["name"]: row for row in report["projects"]}
        self.assertEqual(set(rows), {"Alpha", "Beta", "Gamma", "Delta"})
        self.assertEqual(len(report["projects"]), 4)
        self.assertTrue(rows["Alpha"]["matched_landscape"])
        self.assertEqual(rows["Alpha"]["github_orgs"]["landscape_status"], "Match")
        self.assertEqual(rows["Alpha"]["github_orgs"]["clomonitor_status"], "Mismatch")
        self.assertEqual(rows["Beta"]["maturity"], "Other")
        self.assertFalse(rows["Beta"]["matched_landscape"])
        self.assertEqual(rows["Beta"]["github_orgs"]["clomonitor_status"], "Match")
        self.assertEqual(rows["Delta"]["github_orgs"]["landscape_status"], "Match")
        self.assertFalse(rows["Gamma"]["matched_clomonitor"])
        text = audit.render_markdown(report)
        self.assertIn("| Alpha | graduated | alpha | alpha | Match | alpha, other | Mismatch |", text)
        self.assertIn("| Beta | Other | Missing | Matched |", text)
        self.assertIn("| Gamma | sandbox | Missing | Missing |", text)

    def test_v2_query_requires_valid_resource_data(self):
        with patch.object(fetch.urllib.request, "urlopen", side_effect=fetch.urllib.error.URLError("offline")):
            with self.assertRaisesRegex(RuntimeError, "Network error querying LFX V2"):
                fetch.query_resources("dummy", "project", {"parent": "project:test"})

        class Response:
            def __init__(self, payload):
                self.payload = payload
            def __enter__(self):
                return self
            def __exit__(self, *args):
                return False
            def read(self):
                return json.dumps(self.payload).encode("utf-8")

        for payload in ({}, {"resources": None}, {"resources": [{}]}):
            with self.subTest(payload=payload):
                with patch.object(fetch.urllib.request, "urlopen", return_value=Response(payload)):
                    with self.assertRaises(ValueError):
                        fetch.query_resources("dummy", "project", {"parent": "project:test"})

    def test_invalid_source_snapshots_fail_closed(self):
        with tempfile.TemporaryDirectory() as directory:
            path = Path(directory) / "source.yaml"
            path.write_text("- invalid\n", encoding="utf-8")
            with self.assertRaises(ValueError):
                audit.load_clomonitor_indexes(str(path))
            path.write_text("active_projects: []\n", encoding="utf-8")
            with self.assertRaises(ValueError):
                audit.load_active_pcc_projects(str(path))
            path.write_text("landscape:\n  - category: invalid\n", encoding="utf-8")
            with patch.object(audit, "LANDSCAPE_PATH", str(path)):
                with self.assertRaisesRegex(ValueError, "no items"):
                    audit.build_report()

    def test_active_only_output_preserves_nonstandard_categories(self):
        records = [
            {"Name": "Alpha", "Status": "Active", "Category": "Other", "Foundation": {"ID": fetch.FOUNDATION_ID_CNCF}},
            {"Name": "TAG", "Status": "Active", "Category": "TAG", "Foundation": {"ID": fetch.FOUNDATION_ID_CNCF}},
            {"Name": "Archived", "Status": "Archived", "Category": "Sandbox", "Foundation": {"ID": fetch.FOUNDATION_ID_CNCF}},
        ]
        with tempfile.TemporaryDirectory() as directory:
            output = Path(directory) / "pcc.yaml"
            with (
                patch.object(sys, "argv", ["fetch_pcc_projects.py", "--active-only", "--output", str(output)]),
                patch.object(fetch, "get_lfx_token", return_value="dummy"),
                patch.object(fetch, "fetch_cnc_projects", return_value=[
                    {"name": "Alpha", "slug": "alpha", "status": "Active", "stage": "Active", "category": "Other", "repository_url": "https://github.com/alpha/main"},
                    {"name": "TAG", "slug": "tag", "status": "Active", "stage": "Active", "category": "TAG", "repository_url": "https://github.com/tag/main"},
                    {"name": "Archived", "slug": "archived", "status": "Archived", "stage": "Archived", "category": "Sandbox", "repository_url": "https://github.com/archived/main"},
                ]),
            ):
                fetch.main()
            result = yaml.safe_load(output.read_text(encoding="utf-8"))
        self.assertEqual([row["name"] for row in result["active_projects"]], ["Alpha"])


if __name__ == "__main__":
    unittest.main()