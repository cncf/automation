#!/usr/bin/env python3
import os
from typing import Dict, List, Tuple

from audit_landscape_status import (
    LFX_HEALTH_REL,
    PROJECT_HEALTH_OUTPUT_PATH,
    collect_pcc_expected_statuses,
    generate_aliases_from_landscape,
    load_lfx_health_map,
    load_pcc_yaml,
    normalize_status,
    render_markdown_table,
)
from fetch_lfx_insights_health import normalize_health_tier


def build_health_rows(pcc: dict, health_map: Dict[str, Tuple[str, str]]) -> List[Tuple[str, str, str]]:
    rows = []
    for name, slug, status in collect_pcc_expected_statuses(pcc):
        tier = ""
        for key in generate_aliases_from_landscape(name, {"lfx_slug": slug or ""}):
            if key in health_map:
                tier = normalize_health_tier(health_map[key][0])
                break
        rows.append((name, normalize_status(status), tier))
    return rows


def write_health_report(rows: List[Tuple[str, str, str]], output_path: str) -> None:
    lines = ["# CNCF Project Health", ""]
    categories = ("graduated", "incubating", "sandbox", "forming", "archived", "prospect")
    active = {"graduated", "incubating", "sandbox"}
    healthy_tiers = {"excellent", "healthy", "fair"}

    def section(title: str, selected: List[Tuple[str, str, str]]) -> None:
        lines.extend([f"## {title}", ""])
        if not selected:
            lines.extend(["_No entries._", ""])
            return
        lines.extend(render_markdown_table(
            ["Project", "PCC Status", f"[Insights Health]({LFX_HEALTH_REL})"],
            [[name, status, tier or "-"] for name, status, tier in sorted(selected, key=lambda row: row[0].lower())],
        ))
        lines.append("")

    anomalies = [
        row for row in rows
        if row[1] in active and row[2].lower().removesuffix(" - partial") not in healthy_tiers
    ]
    for category in ("graduated", "incubating", "sandbox"):
        section(f"Anomalies - {category.capitalize()}", [row for row in anomalies if row[1] == category])
    for category in categories:
        section(category.capitalize(), [row for row in rows if row[1] == category])
    os.makedirs(os.path.dirname(output_path), exist_ok=True)
    with open(output_path, "w", encoding="utf-8") as destination:
        destination.write("\n".join(lines) + "\n")


def main() -> None:
    health_map, present = load_lfx_health_map()
    if not present:
        raise SystemExit("LFX Insights health snapshot is missing")
    write_health_report(build_health_rows(load_pcc_yaml(), health_map), PROJECT_HEALTH_OUTPUT_PATH)


if __name__ == "__main__":
    main()