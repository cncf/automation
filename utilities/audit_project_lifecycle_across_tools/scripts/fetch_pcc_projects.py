#!/usr/bin/env python3
import argparse
import json
import os
import sys
import time
import urllib.error
import urllib.parse
import urllib.request
from typing import Dict, List, Any

try:
    import yaml  # type: ignore
except Exception:
    print("Missing dependency: PyYAML. Install with: pip install pyyaml", file=sys.stderr)
    sys.exit(2)


V2_API_URL = "https://lfx-api.v2.cluster.lfx.dev"
FOUNDATION_ID_CNCF = "a0941000002wBz4AAE"
PAGE_SIZE = 100
MAX_PAGES = 50
SLEEP_BETWEEN_CALLS_SECONDS = 0.2
DATASOURCES_DIR = os.path.join(os.getcwd(), "datasources")
OUTPUT_PATH = os.path.join(DATASOURCES_DIR, "pcc_projects.yaml")
USER_AGENT = "cncf-automation/project-status-audit"


def get_lfx_token() -> str:
    token = os.getenv("LFX_TOKEN", "").strip()
    if not token:
        print("Error: LFX_TOKEN environment variable is not set.", file=sys.stderr)
        raise SystemExit(2)
    return token


def field(record: Dict[str, Any], *names: str) -> str:
    for name in names:
        value = record.get(name)
        if value not in (None, ""):
            return str(value).strip()
    return ""


def query_resources(token: str, resource_type: str, filters: Dict[str, str]) -> List[Dict[str, Any]]:
    resources: List[Dict[str, Any]] = []
    page_token = ""
    for _ in range(MAX_PAGES):
        params = {"v": "1", "type": resource_type, "page_size": PAGE_SIZE, **filters}
        if page_token:
            params["page_token"] = page_token
        url = f"{V2_API_URL}/query/resources?{urllib.parse.urlencode(params)}"
        request = urllib.request.Request(
            url,
            headers={"Authorization": f"Bearer {token}", "Accept": "application/json", "User-Agent": USER_AGENT},
        )
        try:
            with urllib.request.urlopen(request, timeout=60) as response:
                payload = json.loads(response.read().decode("utf-8"))
        except urllib.error.HTTPError as exc:
            detail = exc.read().decode("utf-8", errors="replace")[:500]
            raise RuntimeError(f"LFX V2 Query Service returned HTTP {exc.code}: {detail}") from exc
        except urllib.error.URLError as exc:
            raise RuntimeError(f"Network error querying LFX V2: {exc.reason}") from exc
        if not isinstance(payload, dict) or not isinstance(payload.get("resources"), list):
            raise ValueError("Invalid LFX V2 Query Service response: resources must be an array")
        page = payload["resources"]
        for resource in page:
            data = resource.get("data") if isinstance(resource, dict) else None
            if not isinstance(data, dict):
                raise ValueError("Invalid LFX V2 project resource: missing data object")
            resources.append(data)
        page_token = str(payload.get("page_token") or "")
        if not page_token:
            return resources
        if not page:
            raise ValueError("LFX V2 Query Service returned an empty continuation page")
        time.sleep(SLEEP_BETWEEN_CALLS_SECONDS)
    raise RuntimeError("LFX V2 Query Service pagination exceeded the safety limit")


def fetch_cnc_projects(token: str) -> List[Dict[str, Any]]:
    parents = query_resources(token, "project", {"name": "cncf"})
    matches = [record for record in parents if field(record, "slug").casefold() == "cncf"]
    if len(matches) != 1:
        raise RuntimeError(f"Expected one CNCF parent project; Query Service returned {len(matches)} exact slug matches")
    parent_uid = field(matches[0], "uid")
    if not parent_uid:
        raise RuntimeError("CNCF parent project has no V2 UID")
    return query_resources(token, "project", {"parent": f"project:{parent_uid}"})


def normalize_status(record: Dict[str, Any]) -> str:
    raw = field(record, "stage", "status")
    stage = raw.lower()
    category = field(record, "category")

    if raw.casefold() == "formation - disengaged":
        return "Formation - Disengaged"
    if raw.casefold() == "prospect":
        return "Prospect"
    if stage in {"archived", "retired", "inactive"} or category.lower() in {"archived", "retired"}:
        return "Archived"
    if stage in {"formation - exploratory", "formation - engaged", "forming", "exploratory"}:
        return "Formation - Exploratory"
    return "Active"


def project_to_record(p: Dict[str, Any]) -> Dict[str, Any]:
    return {
        "name": field(p, "name"),
        "slug": field(p, "slug"),
        "category": field(p, "category"),
        "status": normalize_status(p),
        "project_logo": field(p, "project_logo", "logo_url"),
        "repository_url": field(p, "repository_url", "repository_url_github"),
    }


def category_rank(category: Any) -> int:
    if category == "TAG":
        return 1
    if category == "Graduated":
        return 2
    if category == "Incubating":
        return 3
    if category == "Sandbox":
        return 4
    return 99


def main() -> int:
    parser = argparse.ArgumentParser(description="Fetch CNCF projects from LFX V2.")
    parser.add_argument("--active-only", action="store_true", help="Write all active CNCF projects except TAGs.")
    parser.add_argument("--output", default=OUTPUT_PATH, help="Output YAML path.")
    args = parser.parse_args()

    os.makedirs(os.path.dirname(os.path.abspath(args.output)), exist_ok=True)
    token = get_lfx_token()
    try:
        projects = fetch_cnc_projects(token)
    except (RuntimeError, ValueError, json.JSONDecodeError) as exc:
        print(f"Error: {exc}", file=sys.stderr)
        return 2

    active_records: List[Dict[str, Any]] = []
    forming_records: List[Dict[str, Any]] = []
    archived_records: List[Dict[str, Any]] = []

    for project in projects:
        name = field(project, "name")
        if not name:
            raise ValueError("V2 project resource has no name")
        record = project_to_record(project)
        status = record["status"]
        if status == "Active":
            active_records.append(record)
        elif status in {"Formation - Exploratory", "Formation - Engaged", "Formation - Disengaged"}:
            if status != "Formation - Disengaged":
                forming_records.append({key: record[key] for key in ("name", "status", "project_logo", "repository_url")})
        elif status == "Prospect":
            archived_records.append(record)
        else:
            archived_records.append(record)

    active_records.sort(key=lambda r: (category_rank(r.get("category")), (r.get("name") or "").lower()))
    forming_records.sort(key=lambda r: (r.get("name") or "").lower())
    archived_records.sort(key=lambda r: (r.get("name") or "").lower())

    category_keys = ["Graduated", "Incubating", "Sandbox"]
    categories: Dict[str, List[Dict[str, Any]]] = {k: [] for k in category_keys}
    for record in active_records:
        category = record.get("category")
        if category in categories:
            categories[category].append(record)

    output: Dict[str, Any] = {"source": "LFX V2 Query Service", "foundation_id": FOUNDATION_ID_CNCF}
    if args.active_only:
        output["active_projects"] = [record for record in active_records if record.get("category") != "TAG"]
        if not output["active_projects"]:
            raise ValueError("No active CNCF projects found; refusing to write an empty snapshot")
    else:
        output.update({"categories": categories, "forming_projects": forming_records, "archived_projects": archived_records})

    os.makedirs(os.path.dirname(os.path.abspath(args.output)), exist_ok=True)
    with open(args.output, "w", encoding="utf-8") as destination:
        yaml.safe_dump(output, destination, sort_keys=False, allow_unicode=True)

    if args.active_only:
        print(f"Wrote {len(output['active_projects'])} active projects to {args.output}")
    else:
        print(
            f"Wrote {sum(len(records) for records in categories.values())} active projects, "
            f"{len(forming_records)} forming projects, and {len(archived_records)} archived projects to {args.output}"
        )
    return 0


if __name__ == "__main__":
    raise SystemExit(main())


