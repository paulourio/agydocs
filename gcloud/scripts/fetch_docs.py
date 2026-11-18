#!/usr/bin/env python3
"""
Google Cloud CLI (gcloud) Documentation Fetcher and Link Rewriter.

Extracts official gcloud reference specifications directly from the local Google Cloud
CLI Calliope command tree (discovering SDK paths portably via `gcloud info`), converts
Calliope help documents into GitHub-Flavored Markdown (GFM), rewrites inter-document
references into local relative file links with code-fence and H1 shielding, verifies
non-empty coverage across every configured domain target, and builds `docs/INDEX.md`.
"""

from __future__ import annotations

import argparse
import json
import os
import re
import shutil
import subprocess
import sys
import tempfile
import urllib.parse
from datetime import UTC, datetime
from pathlib import Path

DOCS_HOST = "https://docs.cloud.google.com"
_REFERENCE_HOSTS = frozenset({"cloud.google.com", "docs.cloud.google.com"})

# Core command groups and topics partitioned by functional cloud domain.
# Use ["*"] to ingest all non-hidden commands recursively under a domain group.
DEFAULT_CATALOG: dict[str, list[str]] = {
    "topic": ["*"],
    "config": [
        "get",
        "get-value",
        "set",
        "list",
        "unset",
        "configurations",
    ],
    "auth": [
        "login",
        "activate-service-account",
        "print-access-token",
        "print-identity-token",
        "application-default",
        "list",
        "revoke",
    ],
    "projects": [
        "create",
        "describe",
        "list",
        "delete",
        "add-iam-policy-binding",
        "get-iam-policy",
        "set-iam-policy",
        "remove-iam-policy-binding",
    ],
    "iam": [
        "service-accounts",
        "roles",
        "policies",
        "workload-identity-pools",
        "workforce-pools",
    ],
    "compute": [
        "instances",
        "disks",
        "snapshots",
        "networks",
        "firewall-rules",
        "network-firewall-policies",
        "routers",
        "instance-templates",
        "instance-groups",
        "operations",
        "ssh",
        "scp",
        "start-iap-tunnel",
    ],
    "container": [
        "clusters",
        "node-pools",
        "operations",
    ],
    "run": [
        "deploy",
        "services",
        "jobs",
        "worker-pools",
    ],
    "functions": [
        "deploy",
        "describe",
        "list",
        "delete",
        "call",
        "logs",
        "upgrade",
    ],
    "storage": [
        "buckets",
        "objects",
        "cp",
        "mv",
        "rm",
        "rsync",
        "cat",
        "ls",
        "sign-url",
        "batch-operations",
    ],
    "pubsub": [
        "topics",
        "subscriptions",
        "snapshots",
    ],
    "secrets": ["*"],
    "kms": [
        "keyrings",
        "keys",
    ],
    "spanner": [
        "instances",
        "databases",
    ],
    "artifacts": [
        "repositories",
        "docker",
    ],
    "logging": [
        "read",
        "write",
        "sinks",
        "metrics",
        "saved-queries",
    ],
    "sql": [
        "instances",
        "databases",
        "users",
        "backups",
        "operations",
        "connect",
        "blue-green-deployments",
    ],
    "services": [
        "enable",
        "disable",
        "list",
        "api-keys",
    ],
}

_CALLIOPE_EXTRACTOR = r"""
import json
import pathlib
import sys

sdk_root = pathlib.Path(sys.argv[1])
out_dir = pathlib.Path(sys.argv[2])
catalog = json.loads(sys.argv[3])

sys.path.insert(0, str(sdk_root / "lib" / "third_party"))
sys.path.insert(0, str(sdk_root / "lib"))

from googlecloudsdk import gcloud_main
from googlecloudsdk.calliope import markdown

cli = gcloud_main.CreateCLI([])
top = cli._TopElement()

def collect_leaves(node, allow_root_hidden=False):
    node.LoadAllSubElements(recursive=True, ignore_load_errors=False)
    leaves = []
    def _walk(cur, is_root=False):
        if cur.IsHidden() and not (is_root and allow_root_hidden):
            return
        if not cur.is_group:
            leaves.append(cur)
            return
        if cur.commands:
            for _, cmd in sorted(cur.commands.items()):
                _walk(cmd)
        if cur.groups:
            for _, grp in sorted(cur.groups.items()):
                _walk(grp)
    _walk(node, is_root=True)
    return leaves

manifest = []
missing_targets = []

for domain, subtargets in catalog.items():
    dom_el = top.LoadSubElement(domain.replace("-", "_"))
    if dom_el is None:
        missing_targets.append(f"gcloud.{domain}")
        continue

    if subtargets == ["*"]:
        leaves = collect_leaves(dom_el)
        if not leaves:
            missing_targets.append(f"gcloud.{domain}.*")
        nodes = leaves
    else:
        nodes = []
        for sub in subtargets:
            sub_el = dom_el.LoadSubElement(sub.replace("-", "_"))
            if sub_el is None:
                missing_targets.append(f"gcloud.{domain}.{sub}")
                continue
            sub_leaves = collect_leaves(sub_el, allow_root_hidden=True)
            if not sub_leaves:
                missing_targets.append(f"gcloud.{domain}.{sub} (0 leaves)")
                continue
            nodes.extend(sub_leaves)

    seen_paths = set()
    for leaf in nodes:
        parts = leaf.GetPath()[1:]  # drop leading 'gcloud'
        canonical = "/".join(parts)
        if canonical in seen_paths:
            continue
        seen_paths.add(canonical)
        raw_md = markdown.Markdown(leaf)
        dest = out_dir / canonical
        dest.parent.mkdir(parents=True, exist_ok=True)
        dest.write_text(raw_md, encoding="utf-8")
        manifest.append(canonical)

if missing_targets:
    sys.stderr.write("Missing or empty catalog targets: " + ", ".join(missing_targets) + "\n")
    sys.exit(2)

print(json.dumps({"count": len(manifest)}))
"""


def normalize_doc_path(path_or_url: str) -> str:
    """
    Normalizes a gcloud doc path, Calliope link target, or URL to a canonical slash path.
    Examples:
      'https://cloud.google.com/sdk/gcloud/reference/compute/instances/create' -> 'compute/instances/create'
      'gcloud.compute.instances' -> 'compute/instances'
      'gcloud/topic/filters' -> 'topic/filters'
    """
    parsed = urllib.parse.urlparse(path_or_url)
    p = parsed.path if parsed.path else path_or_url
    p = p.strip().rstrip("/")

    prefixes = [
        "/sdk/gcloud/reference/",
        "sdk/gcloud/reference/",
        "/docs/reference/",
        "docs/reference/",
        "gcloud/",
    ]
    for pref in prefixes:
        if p.startswith(pref):
            p = p[len(pref) :]
            break

    if p.startswith("gcloud."):
        p = p[len("gcloud.") :].replace(".", "/")

    if p.endswith(".md.txt"):
        p = p[:-7]
    elif p.endswith((".md", ".html")):
        p = p.rsplit(".", 1)[0]

    return p.strip("/")


def categorize_path(path: str) -> str:
    """Categorizes a canonical path into one of the configured domain folders."""
    first = path.split("/", 1)[0]
    if first in DEFAULT_CATALOG:
        return first
    return "general"


def mask_code_blocks(text: str) -> tuple[str, list[str]]:
    """
    Replaces fenced code blocks (``` ... ``` or ~~~ ... ~~~) and inline code spans
    with deterministic placeholders to protect code tokens from regex rewriting.
    """
    blocks: list[str] = []

    def replace_fenced(match: re.Match[str]) -> str:
        idx = len(blocks)
        blocks.append(match.group(0))
        return f"___CODE_BLOCK_{idx:05d}___"

    fenced_pattern = re.compile(
        r"(```[^\n]*\n[\s\S]*?\n```|~~~[^\n]*\n[\s\S]*?\n~~~)", re.MULTILINE
    )
    masked = fenced_pattern.sub(replace_fenced, text)

    def replace_inline(match: re.Match[str]) -> str:
        idx = len(blocks)
        blocks.append(match.group(0))
        return f"___CODE_BLOCK_{idx:05d}___"

    inline_pattern = re.compile(r"(`[^`\n]+`)")
    masked = inline_pattern.sub(replace_inline, masked)

    return masked, blocks


def unmask_code_blocks(text: str, blocks: list[str]) -> str:
    """Restores masked code blocks in deterministic placeholder order."""
    unmasked = text
    for idx, block in enumerate(blocks):
        placeholder = f"___CODE_BLOCK_{idx:05d}___"
        unmasked = unmasked.replace(placeholder, block)
    return unmasked


def _clean_synopsis_markup(text: str) -> str:
    """Strips Calliope inline bold/italic delimiters from SYNOPSIS command signatures."""
    cleaned = text.replace("`", "").replace("*", "")
    cleaned = re.sub(
        r"(?<![A-Za-z0-9])_([A-Z0-9][A-Z0-9_.\-\s]*[A-Z0-9.])_(?![A-Za-z0-9])",
        r"\1",
        cleaned,
    )
    return cleaned.strip()


def _clean_definition_term(term: str) -> str:
    """Formats Calliope AsciiDoc definition terms (*--flag*=_VAL_ or _ARG_) into clean GFM."""
    t = term.strip()
    # Convert flag / positional patterns like `*--secret*=_SECRET_` into `--secret=SECRET`
    if t.startswith(("*--", "*-", "_")) and " " not in t:
        plain = t.replace("*", "")
        plain = re.sub(
            r"(?<![A-Za-z0-9])_([A-Za-z0-9_.\-]+)_(?![A-Za-z0-9])", r"\1", plain
        )
        return f"`{plain}`"
    # General mixed terms like `*NOT* _term-1_` -> `**NOT** *term-1*`
    t = re.sub(r"\*([^*]+)\*", r"**\1**", t)
    return t


def convert_calliope_markdown_to_gfm(raw_md: str, command_title: str) -> str:
    """
    Converts Calliope's internal Markdown/AsciiDoc hybrid (`markdown.Markdown(node)`)
    into clean, standard GitHub-Flavored Markdown (GFM).
    """
    lines = raw_md.splitlines()
    out: list[str] = [f"# {command_title}", ""]

    i = 0
    if lines and lines[0].startswith("# "):
        i = 1

    in_synopsis = False
    synopsis_buf: list[str] = []
    in_fence = False

    while i < len(lines):
        line = lines[i]

        # Track existing fenced code blocks verbatim
        if line.lstrip().startswith(("```", "~~~")):
            in_fence = not in_fence
            out.append(line)
            i += 1
            continue

        if in_fence:
            out.append(line)
            i += 1
            continue

        # Flush SYNOPSIS when hitting the next ## section
        if in_synopsis and line.startswith("## "):
            syn_text = "\n".join(
                _clean_synopsis_markup(s) for s in synopsis_buf if s.strip()
            )
            if syn_text:
                out.append("```bash")
                out.append(syn_text)
                out.append("```")
                out.append("")
            synopsis_buf = []
            in_synopsis = False

        if line.startswith("## "):
            section = line[3:].strip()
            out.append(f"## {section}")
            out.append("")
            if section == "SYNOPSIS":
                in_synopsis = True
            i += 1
            continue

        if in_synopsis:
            synopsis_buf.append(line)
            i += 1
            continue

        # Convert indented `$ gcloud ...` shell examples (2 or 4 leading spaces) into fenced bash blocks
        ex_match = re.match(r"^( {2,6})\$ (\S.*)$", line)
        if ex_match:
            base_indent = len(ex_match.group(1))
            first_cmd = re.sub(
                r"\*?link:gcloud(?:/[a-zA-Z0-9_/\-]+)?\[([^\]]+)\]\*?",
                r"\1",
                ex_match.group(2),
            )
            cmd_lines: list[str] = [first_cmd]
            i += 1
            while i < len(lines):
                nxt = lines[i]
                nxt_ex = re.match(r"^( {2,6})\$ (\S.*)$", nxt)
                if nxt_ex:
                    cleaned_nxt = re.sub(
                        r"\*?link:gcloud(?:/[a-zA-Z0-9_/\-]+)?\[([^\]]+)\]\*?",
                        r"\1",
                        nxt_ex.group(2),
                    )
                    cmd_lines.append(cleaned_nxt)
                    i += 1
                elif nxt.startswith(" " * (base_indent + 2)) and nxt.strip():
                    cleaned_cont = re.sub(
                        r"\*?link:gcloud(?:/[a-zA-Z0-9_/\-]+)?\[([^\]]+)\]\*?",
                        r"\1",
                        nxt[base_indent:],
                    )
                    cmd_lines.append(cleaned_cont)
                    i += 1
                else:
                    break
            out.append("```bash")
            out.extend(cmd_lines)
            out.append("```")
            out.append("")
            continue

        # Standalone AsciiDoc '+' list continuation marker
        if line.strip() == "+":
            out.append("")
            i += 1
            continue

        # Argument group callout `:: Group description`
        grp_match = re.match(r"^::\s+(.+)$", line)
        if grp_match:
            out.append(f"> **Argument Group:** {grp_match.group(1).strip()}")
            out.append("")
            i += 1
            continue

        # Inline AsciiDoc definition list item (`*number*::: description`)
        inline_def_match = re.match(r"^([^\n:]+?)::{2,4}\s+(.+)$", line)
        if inline_def_match and not line.lstrip().startswith("http"):
            formatted_term = _clean_definition_term(inline_def_match.group(1))
            out.append(f"- {formatted_term}: {inline_def_match.group(2).strip()}")
            i += 1
            continue

        # AsciiDoc definition list terms (`term::`, `term:::`, `term::::`)
        def_match = re.match(r"^([^\n:]+?)::{1,4}\s*$", line)
        if def_match and not line.lstrip().startswith("http"):
            formatted_term = _clean_definition_term(def_match.group(1))
            out.append("")
            out.append(f"- {formatted_term}")
            out.append("")
            i += 1
            continue

        out.append(line)
        i += 1

    if in_synopsis and synopsis_buf:
        syn_text = "\n".join(
            _clean_synopsis_markup(s) for s in synopsis_buf if s.strip()
        )
        if syn_text:
            out.append("```bash")
            out.append(syn_text)
            out.append("```")
            out.append("")

    content = "\n".join(out)
    content = re.sub(r"\n{3,}", "\n\n", content).strip() + "\n"
    return content


def convert_raw_help_to_markdown(raw_text: str, command_title: str) -> str:
    """
    Fallback converter transforming plain-text manpage output into clean GFM without
    4-space prose indentation or mid-sentence H3 splits.
    """
    lines = raw_text.splitlines()
    md_lines: list[str] = [f"# {command_title}", ""]

    in_synopsis = False
    synopsis_buffer: list[str] = []

    for idx, line in enumerate(lines):
        if re.match(r"^[A-Z][A-Z0-9 _\-]{1,30}$", line):
            section_name = line.strip()
            if in_synopsis and synopsis_buffer:
                md_lines.append("```bash")
                md_lines.extend(s.strip() for s in synopsis_buffer if s.strip())
                md_lines.append("```")
                md_lines.append("")
                synopsis_buffer = []
                in_synopsis = False

            md_lines.append(f"## {section_name}")
            md_lines.append("")
            if section_name == "SYNOPSIS":
                in_synopsis = True
            continue

        if in_synopsis:
            synopsis_buffer.append(line)
            continue

        # True manpage subsections are indented by exactly 2 spaces, preceded/followed by blank lines
        prev_blank = idx == 0 or not lines[idx - 1].strip()
        sub_match = re.match(r"^  ([A-Z][a-zA-Z0-9 \-_]{1,50})$", line)
        if sub_match and prev_blank and not line.strip().startswith("--"):
            md_lines.append("")
            md_lines.append(f"### {sub_match.group(1).strip()}")
            md_lines.append("")
            continue

        # Dedent standard 4-space manpage body margins so prose is not rendered as code blocks
        if line.startswith("    "):
            md_lines.append(line[4:])
        else:
            md_lines.append(line)

    if in_synopsis and synopsis_buffer:
        md_lines.append("```bash")
        md_lines.extend(s.strip() for s in synopsis_buffer if s.strip())
        md_lines.append("```")
        md_lines.append("")

    content = "\n".join(md_lines)
    content = re.sub(r"\n{3,}", "\n\n", content).strip() + "\n"
    return content


def rewrite_links(
    content: str, current_file: Path, doc_mapping: dict[str, Path]
) -> str:
    """
    Rewrites Calliope `link:` macros, Cloud SDK reference URLs, and topic references
    to relative Markdown file paths while protecting H1 headers and code spans/fences.
    """
    header_line = ""
    body = content
    if content.startswith("# "):
        parts = content.split("\n", 1)
        header_line = parts[0]
        body = parts[1] if len(parts) > 1 else ""

    fenced_only_pattern = re.compile(
        r"(```[^\n]*\n[\s\S]*?\n```|~~~[^\n]*\n[\s\S]*?\n~~~)", re.MULTILINE
    )
    fenced_blocks: list[str] = []

    def mask_fenced_only(match: re.Match[str]) -> str:
        idx = len(fenced_blocks)
        fenced_blocks.append(match.group(0))
        return f"___FENCED_BLOCK_{idx:05d}___"

    body_no_fences = fenced_only_pattern.sub(mask_fenced_only, body)
    resolved_self = current_file.resolve()

    # 1. Rewrite Calliope `link:gcloud/...[anchor]` macros BEFORE inline backtick masking
    #    so unbalanced TeX quotes (``foo' / `bar') in upstream help text cannot shield them.
    def replace_calliope_link(match: re.Match[str]) -> str:
        subpath = match.group(1) or ""
        anchor = " ".join(match.group(2).split())
        norm = normalize_doc_path(subpath) if subpath else ""
        if norm and norm in doc_mapping:
            target_path = doc_mapping[norm]
            if target_path.resolve() != resolved_self:
                rel_path = os.path.relpath(target_path, current_file.parent)
                return f"[`{anchor}`]({rel_path})"
        return f"`{anchor}`"

    calliope_link_regex = re.compile(
        r"(?:\$\s+)?\*?link:gcloud(?:/([a-zA-Z0-9_/\-]+))?\[([^\]]+)\]\*?(?:\(\d+\))?"
    )
    body_no_fences = calliope_link_regex.sub(replace_calliope_link, body_no_fences)

    # Restore fenced blocks, then mask both fenced and inline code spans for remaining URL rewrites
    for idx, fb in enumerate(fenced_blocks):
        body_no_fences = body_no_fences.replace(f"___FENCED_BLOCK_{idx:05d}___", fb)

    masked, blocks = mask_code_blocks(body_no_fences)

    # 2. Rewrite empty-anchor Calliope URLs: [](https://...)
    def replace_empty_anchor_link(match: re.Match[str]) -> str:
        target = match.group(1).strip()
        parsed = urllib.parse.urlparse(target)
        if parsed.netloc in _REFERENCE_HOSTS and parsed.path.startswith(
            "/sdk/gcloud/reference/"
        ):
            norm = normalize_doc_path(parsed.path)
            if norm in doc_mapping and doc_mapping[norm].resolve() != resolved_self:
                rel_path = os.path.relpath(doc_mapping[norm], current_file.parent)
                hash_suffix = f"#{parsed.fragment}" if parsed.fragment else ""
                label = f"gcloud {norm.replace('/', ' ')}"
                return f"[`{label}`]({rel_path}{hash_suffix})"
        return f"<{target}>"

    empty_anchor_regex = re.compile(r"\[\]\((https?://[^\)\s]+)\)")
    masked = empty_anchor_regex.sub(replace_empty_anchor_link, masked)

    # 3. Rewrite Cloud SDK reference URLs and normalize site-relative Cloud Docs paths
    def replace_md_link(match: re.Match[str]) -> str:
        anchor = match.group(1)
        target = match.group(2).strip()
        if target.startswith(("mailto:", "#")):
            return match.group(0)
        if target.startswith("/"):
            target = f"{DOCS_HOST}{target}"
        elif not target.startswith(("http://", "https://")) and "/docs/" in target:
            target = f"{DOCS_HOST}/{target.lstrip('/')}"

        if target.startswith(("http://", "https://")):
            parsed = urllib.parse.urlparse(target)
            if parsed.netloc in _REFERENCE_HOSTS and parsed.path.startswith(
                "/sdk/gcloud/reference/"
            ):
                norm = normalize_doc_path(parsed.path)
                if norm in doc_mapping and doc_mapping[norm].resolve() != resolved_self:
                    target_path = doc_mapping[norm]
                    rel_path = os.path.relpath(target_path, current_file.parent)
                    hash_suffix = f"#{parsed.fragment}" if parsed.fragment else ""
                    return f"[{anchor}]({rel_path}{hash_suffix})"
        return f"[{anchor}]({target})"

    md_link_regex = re.compile(r"\[([^\]]+)\]\(([^\)\s]+)\)")
    masked = md_link_regex.sub(replace_md_link, masked)

    # 4. Rewrite unlinked prose references to `gcloud topic <name>` (not already inside `[...]`)
    def replace_topic_ref(match: re.Match[str]) -> str:
        topic_name = match.group(1)
        key = f"topic/{topic_name}"
        if key in doc_mapping and doc_mapping[key].resolve() != resolved_self:
            rel_path = os.path.relpath(doc_mapping[key], current_file.parent)
            return f"[`gcloud topic {topic_name}`]({rel_path})"
        return f"`gcloud topic {topic_name}`"

    topic_regex = re.compile(r"(?<!\[`)(?:\$ )?\bgcloud topic ([a-z\-]+)\b(?!`\])")
    masked = topic_regex.sub(replace_topic_ref, masked)

    restored_body = unmask_code_blocks(masked, blocks)
    full = f"{header_line}\n{restored_body}" if header_line else restored_body
    return full.rstrip() + "\n"


def generate_index_markdown(
    docs_dir: Path, doc_mapping: dict[str, Path], sdk_version: str = "unknown"
) -> str:
    """Generates INDEX.md listing all ingested documentation grouped by domain."""
    now = datetime.now(UTC).strftime("%Y-%m-%d %H:%M:%S UTC")
    lines: list[str] = [
        "# Google Cloud CLI Documentation Catalog",
        "",
        f"Generated: {now} | SDK Version: {sdk_version} | Total Documents: {len(doc_mapping)}",
        "",
        "This directory contains local offline mirrors of Google Cloud CLI command specifications.",
        "Cross-references use relative local links to eliminate runtime network latency.",
        "",
        "## Domain Navigation Matrix",
        "",
    ]

    domains = sorted({categorize_path(k) for k in doc_mapping})

    for domain in domains:
        lines.append(f"### {domain.upper()}")
        lines.append("")
        items = sorted(k for k in doc_mapping if categorize_path(k) == domain)
        for item in items:
            path = doc_mapping[item]
            rel_path = os.path.relpath(path, docs_dir)
            title = item.replace("/", " ")
            lines.append(f"- [`gcloud {title}`]({rel_path})")
        lines.append("")

    return "\n".join(lines).rstrip() + "\n"


def discover_gcloud_sdk() -> tuple[Path, Path, str]:
    """Portably discovers the installed Google Cloud SDK root, bundled Python, and SDK version."""
    res = subprocess.run(
        [
            "gcloud",
            "info",
            "--format=json(installation.sdk_root,basic.python_location,basic.version)",
            "--quiet",
        ],
        capture_output=True,
        text=True,
        check=False,
    )
    if res.returncode != 0:
        raise RuntimeError(f"Failed to query `gcloud info`: {res.stderr.strip()}")

    data = json.loads(res.stdout)
    sdk_root = Path(data["installation"]["sdk_root"])
    python_bin = Path(data["basic"]["python_location"])
    sdk_version = str(data.get("basic", {}).get("version", "unknown"))
    if not sdk_root.is_dir() or not python_bin.is_file():
        raise RuntimeError(
            f"Invalid SDK paths returned by `gcloud info`: sdk_root={sdk_root}, python={python_bin}"
        )
    return sdk_root, python_bin, sdk_version


def extract_local_help_docs(output_docs_dir: Path) -> dict[str, Path]:
    """
    Extracts native Calliope Markdown documents for all configured domains in
    `DEFAULT_CATALOG`, converts them to clean GFM, rewrites inter-document links,
    and writes `INDEX.md` and `README.md`.
    """
    sdk_root, bundled_python, sdk_version = discover_gcloud_sdk()

    with tempfile.TemporaryDirectory() as tmp_dir:
        tmp_path = Path(tmp_dir)
        catalog_json = json.dumps(DEFAULT_CATALOG)

        print(
            f"==> Extracting Calliope command specifications across {len(DEFAULT_CATALOG)} cloud domains..."
        )
        res = subprocess.run(
            [
                str(bundled_python),
                "-c",
                _CALLIOPE_EXTRACTOR,
                str(sdk_root),
                str(tmp_path),
                catalog_json,
            ],
            capture_output=True,
            text=True,
            check=False,
        )
        if res.returncode != 0:
            raise RuntimeError(
                f"Calliope documentation extraction failed (exit {res.returncode}): {res.stderr.strip()}"
            )

        # Clean existing domain subdirectories to remove stale or orphaned mirrors
        for child in output_docs_dir.iterdir():
            if child.is_dir():
                shutil.rmtree(child)

        doc_mapping: dict[str, Path] = {}
        processed_files: list[tuple[Path, Path, str]] = []

        for root, _, files in sorted(os.walk(tmp_path)):
            for file in sorted(files):
                if file.startswith("."):
                    continue
                src_file = Path(root) / file
                rel = src_file.relative_to(tmp_path)
                parts = list(rel.parts)

                canonical = "/".join(parts)
                domain = categorize_path(canonical)
                target_dir = output_docs_dir / domain
                target_dir.mkdir(parents=True, exist_ok=True)

                filename = "-".join(parts) + ".md"
                dest_file = target_dir / filename

                doc_mapping[canonical] = dest_file
                processed_files.append((src_file, dest_file, canonical))

        print(
            f"==> Converting {len(processed_files)} Calliope specifications into GitHub-Flavored Markdown..."
        )
        for src_file, dest_file, canonical in processed_files:
            raw_md = src_file.read_text(encoding="utf-8", errors="replace")
            title = f"gcloud {canonical.replace('/', ' ')}"
            md_content = convert_calliope_markdown_to_gfm(raw_md, title)
            dest_file.write_text(md_content, encoding="utf-8")

        print("==> Rewriting inter-document relative links...")
        for _, dest_file, _ in processed_files:
            content = dest_file.read_text(encoding="utf-8")
            rewritten = rewrite_links(content, dest_file, doc_mapping)
            dest_file.write_text(rewritten, encoding="utf-8")

        index_md = generate_index_markdown(
            output_docs_dir, doc_mapping, sdk_version=sdk_version
        )
        (output_docs_dir / "INDEX.md").write_text(index_md, encoding="utf-8")

        readme_lines = [
            "# Google Cloud CLI Ingested Documentation Mirror",
            "",
            f"This directory stores offline reference mirrors for {len(doc_mapping)} `gcloud` commands and topics across {len(DEFAULT_CATALOG)} cloud domains (Google Cloud SDK {sdk_version}).",
            "All pages are converted directly from Calliope specifications into GitHub-Flavored Markdown and cross-linked locally.",
            "",
            "Consult [INDEX.md](INDEX.md) for the complete command navigation matrix.",
            "",
        ]
        (output_docs_dir / "README.md").write_text(
            "\n".join(readme_lines), encoding="utf-8"
        )

        return doc_mapping


def main() -> int:
    parser = argparse.ArgumentParser(
        description="Fetch and format gcloud documentation locally."
    )
    parser.add_argument(
        "--output-dir",
        type=Path,
        default=Path(__file__).resolve().parent.parent / "docs",
        help="Target output directory for ingested documentation",
    )
    args = parser.parse_args()

    output_dir: Path = args.output_dir
    output_dir.mkdir(parents=True, exist_ok=True)

    mapping = extract_local_help_docs(output_dir)
    print(f"Successfully ingested {len(mapping)} documentation files into {output_dir}")
    return 0


if __name__ == "__main__":
    sys.exit(main())
