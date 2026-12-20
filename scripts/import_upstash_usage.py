#!/usr/bin/env python3
"""Import Upstash Redis usage into Mathua's infra_usage_samples table.

The script calls the Upstash Developer API with HTTP Basic authentication,
maps documented scalar fields to stable metric names, computes the same
idempotent record hash as ``storage.hashInfraRecord`` and either prints a
dry-run summary or applies deterministic insert SQL.

Authentication and credentials
------------------------------
Credentials are read from the environment only:

- ``UPSTASH_EMAIL``: Upstash account email, used as the Basic auth username.
- ``UPSTASH_API_KEY``: read-only Developer API key from Upstash Console >
  Account > Developer API.
- ``UPSTASH_DATABASE_ID``: the Redis database id, or pass ``--database-id``.

The Developer API works only for native Upstash accounts. Databases created
through a marketplace or Fly.io cannot use it. The script never prints the
email, the API key, the Authorization header or the raw provider payload.
The database metadata request always passes ``credentials=hide`` so the
response does not carry database passwords or REST tokens.

Snapshot semantics
------------------
``daily_*`` fields are today's running usage and can be treated as additive
daily samples when the script runs once per UTC day. ``month_to_date_*``
fields are cumulative snapshots for the current UTC month. Never sum two
rows for the same metric and month. ``current_storage_bytes`` is a
point-in-time snapshot.

The month-to-date billing float is stored only as the
``month_to_date_billing_usd`` usage sample. It is never inserted into
``infra_billing_records``. Repeated imports of a cumulative snapshot must
not become additive billing records.

Dry-run and apply
-----------------
Dry-run is the default. ``--apply`` pipes the SQL to
``neon psql <branch> -- ...`` unless ``--psql-command`` overrides the target.
The insert uses ``ON CONFLICT (record_hash) DO NOTHING``, so an identical
rerun leaves existing rows unchanged. Connection strings and credentials
are redacted from error output.

Examples
--------
Dry-run::

    UPSTASH_EMAIL=owner@example.com UPSTASH_API_KEY=... \\
    UPSTASH_DATABASE_ID=96ad0856-03b1-4ee7-9666-e81abd0349e1 \\
    python3 scripts/import_upstash_usage.py --period 1d

Apply::

    UPSTASH_EMAIL=owner@example.com UPSTASH_API_KEY=... \\
    UPSTASH_DATABASE_ID=96ad0856-03b1-4ee7-9666-e81abd0349e1 \\
    python3 scripts/import_upstash_usage.py --period 1d --apply
"""
from __future__ import annotations

import argparse
import base64
import hashlib
import json
import math
import os
import re
import shlex
import subprocess
import sys
import urllib.error
import urllib.parse
import urllib.request
from dataclasses import dataclass
from datetime import date, datetime, timezone
from typing import Any, Iterable, Mapping, Sequence

PROVIDER = "upstash"
RESOURCE = "redis"
SOURCE = "upstash_developer_api"
API_BASE_URL = "https://api.upstash.com/v2"
DEFAULT_PERIOD = "1d"
ALLOWED_PERIODS = ("1h", "3h", "12h", "1d", "3d", "7d", "30d")
USER_AGENT = "mathua-upstash-usage-import/1"
MAX_ERROR_DETAIL = 1200
MAX_ERROR_BODY_BYTES = 4096
MAX_RESPONSE_BYTES = 5 * 1024 * 1024

# Upstash stats scalar field -> (Mathua metric name, unit, period scope).
METRIC_MAP: dict[str, tuple[str, str, str]] = {
    # Daily additive metrics (today's running totals; run once per UTC day).
    "daily_net_commands": ("daily_net_commands", "commands", "daily"),
    "daily_read_requests": ("daily_read_requests", "requests", "daily"),
    "daily_write_requests": ("daily_write_requests", "requests", "daily"),
    "dailybandwidth": ("daily_bandwidth_bytes", "bytes", "daily"),
    # Month-to-date snapshots. Never sum multiple rows for the same month.
    "total_monthly_requests": (
        "month_to_date_requests",
        "requests",
        "month_to_date",
    ),
    "total_monthly_read_requests": (
        "month_to_date_read_requests",
        "requests",
        "month_to_date",
    ),
    "total_monthly_write_requests": (
        "month_to_date_write_requests",
        "requests",
        "month_to_date",
    ),
    "total_monthly_bandwidth": (
        "month_to_date_bandwidth_bytes",
        "bytes",
        "month_to_date",
    ),
    "total_monthly_storage": (
        "month_to_date_storage_bytes",
        "bytes",
        "month_to_date",
    ),
    "total_monthly_billing": (
        "month_to_date_billing_usd",
        "USD",
        "month_to_date",
    ),
    # Point-in-time snapshot.
    "current_storage": ("current_storage_bytes", "bytes", "current"),
}

DATABASE_ID_RE = re.compile(r"^[A-Za-z0-9][A-Za-z0-9_-]{0,127}$")
SAFE_FIELD_RE = re.compile(r"^[A-Za-z0-9_]{1,64}$")


class ImportInputError(ValueError):
    """Raised when operator input is invalid."""


@dataclass(frozen=True)
class UsageRow:
    provider: str
    resource: str
    metric: str
    period_start: str
    period_end: str
    value: float
    unit: str
    source: str
    record_hash: str

    def sort_key(self) -> tuple[str, str, str, str, str, str]:
        return (
            self.period_start,
            self.period_end,
            self.provider,
            self.resource,
            self.metric,
            self.unit,
        )


@dataclass(frozen=True)
class ParseResult:
    rows: tuple[UsageRow, ...]
    skipped: tuple[str, ...]


@dataclass(frozen=True)
class DatabaseMetadata:
    database_id: str = ""
    database_type: str = ""
    plan_type: str = ""
    state: str = ""
    region: str = ""


def format_value(value: float) -> str:
    """Format a sample value the way storage.hashInfraRecord does."""
    return f"{float(value):.6f}"


def hash_infra_record(parts: Iterable[str]) -> str:
    """Match internal/storage/usage.go hashInfraRecord byte for byte."""
    digest = hashlib.sha256()
    for part in parts:
        digest.update(part.encode("utf-8"))
        digest.update(b"\x00")
    return digest.hexdigest()[:32]


def record_hash(
    provider: str,
    resource: str,
    metric: str,
    period_start: str,
    period_end: str,
    unit: str,
    source: str,
    value: float,
) -> str:
    return hash_infra_record(
        (
            provider.strip().lower(),
            resource.strip(),
            metric.strip(),
            period_start.strip(),
            period_end.strip(),
            unit.strip(),
            source.strip(),
            format_value(value),
        )
    )


def normalize_database_id(raw: str) -> str:
    text = raw.strip()
    if not text:
        raise ImportInputError("--database-id or UPSTASH_DATABASE_ID is required")
    if not DATABASE_ID_RE.fullmatch(text):
        raise ImportInputError(
            "database id must match [A-Za-z0-9_-] and be 1-128 characters"
        )
    return text


def normalize_period(raw: str, *, allow_30d: bool = False) -> str:
    text = raw.strip()
    if text not in ALLOWED_PERIODS:
        raise ImportInputError(
            "--period must be one of: " + ", ".join(ALLOWED_PERIODS)
        )
    if text == "30d" and not allow_30d:
        raise ImportInputError(
            "--period 30d requires --allow-30d-period "
            "(Upstash Pro or Production Pack only)"
        )
    return text


def load_credentials() -> tuple[str, str]:
    email = os.environ.get("UPSTASH_EMAIL", "").strip()
    api_key = os.environ.get("UPSTASH_API_KEY", "").strip()
    if not email:
        raise ImportInputError("UPSTASH_EMAIL is required")
    if ":" in email or any(ch.isspace() or ord(ch) < 32 for ch in email):
        raise ImportInputError("UPSTASH_EMAIL must be a single-line email value")
    if not api_key:
        raise ImportInputError("UPSTASH_API_KEY is required")
    if any(ch.isspace() or ord(ch) < 32 for ch in api_key):
        raise ImportInputError("UPSTASH_API_KEY must be a single-line value")
    return email, api_key


def basic_auth_header(email: str, api_key: str) -> str:
    encoded = base64.b64encode(f"{email}:{api_key}".encode("utf-8")).decode("ascii")
    return f"Basic {encoded}"


def build_database_url(database_id: str) -> str:
    quoted = urllib.parse.quote(normalize_database_id(database_id), safe="")
    query = urllib.parse.urlencode({"credentials": "hide"})
    return f"{API_BASE_URL}/redis/database/{quoted}?{query}"


def build_stats_url(database_id: str, period: str) -> str:
    quoted = urllib.parse.quote(normalize_database_id(database_id), safe="")
    query = urllib.parse.urlencode({"period": normalize_period(period, allow_30d=True)})
    return f"{API_BASE_URL}/redis/stats/{quoted}?{query}"


def redact_sensitive(text: str, secrets: Iterable[str] = ()) -> str:
    """Remove credentials and connection strings from operator-facing text."""
    redacted = str(text)
    candidates = [
        os.environ.get("UPSTASH_EMAIL", ""),
        os.environ.get("UPSTASH_API_KEY", ""),
        *secrets,
    ]
    env_email = os.environ.get("UPSTASH_EMAIL", "").strip()
    env_key = os.environ.get("UPSTASH_API_KEY", "").strip()
    if env_email and env_key:
        candidates.append(basic_auth_header(env_email, env_key).split(" ", 1)[1])
    for secret in sorted({value for value in candidates if value}, key=len, reverse=True):
        redacted = redacted.replace(secret, "[REDACTED]")
    redacted = re.sub(
        r"(?i)(authorization\s*:\s*(?:basic|bearer)\s+)\S+", r"\1[REDACTED]", redacted
    )
    redacted = re.sub(r"(?i)(\bbasic\s+)[A-Za-z0-9+/=]{8,}", r"\1[REDACTED]", redacted)
    redacted = re.sub(r"(?i)(\bbearer\s+)\S+", r"\1[REDACTED]", redacted)
    redacted = re.sub(
        r"(?i)([?&](?:api_key|apikey|api-key|token|password|secret)=)[^&\s\"']+",
        r"\1[REDACTED]",
        redacted,
    )
    redacted = re.sub(
        r"(?i)(postgres(?:ql)?://)[^\s\"']+", r"\1[REDACTED]", redacted
    )
    redacted = re.sub(r"(?i)(password\s*[=:]\s*)\S+", r"\1[REDACTED]", redacted)
    return redacted


def error_detail(stderr: str, stdout: str, secrets: Iterable[str] = ()) -> str:
    raw = (stderr or stdout or "").strip()
    if not raw:
        return ""
    safe = redact_sensitive(raw, secrets)
    if len(safe) > MAX_ERROR_DETAIL:
        safe = safe[:MAX_ERROR_DETAIL] + "..."
    return safe


def urlopen(request: urllib.request.Request, timeout: float) -> Any:
    """Indirection so tests can replace the HTTP transport."""
    return urllib.request.urlopen(request, timeout=timeout)


def _http_error_detail(exc: urllib.error.HTTPError, secrets: Iterable[str]) -> str:
    body = ""
    try:
        raw = exc.read(MAX_ERROR_BODY_BYTES)
        if isinstance(raw, bytes):
            body = raw.decode("utf-8", errors="replace")
        elif isinstance(raw, str):
            body = raw
    except (OSError, ValueError):
        body = ""
    finally:
        exc.close()
    reason = exc.reason if isinstance(exc.reason, str) else ""
    detail = error_detail(body, reason, secrets)
    if len(detail) > MAX_ERROR_DETAIL:
        detail = detail[:MAX_ERROR_DETAIL] + "..."
    return detail


def http_get_json(
    url: str,
    *,
    email: str,
    api_key: str,
    timeout: float,
) -> Any:
    header = basic_auth_header(email, api_key)
    secrets = (email, api_key, header, header.split(" ", 1)[1])
    request = urllib.request.Request(
        url,
        method="GET",
        headers={
            "Authorization": header,
            "Accept": "application/json",
            "User-Agent": USER_AGENT,
        },
    )
    try:
        with urlopen(request, timeout=timeout) as response:
            raw = response.read(MAX_RESPONSE_BYTES + 1)
    except urllib.error.HTTPError as exc:
        detail = _http_error_detail(exc, secrets)
        suffix = f": {detail}" if detail else ""
        raise RuntimeError(
            f"Upstash API request failed with HTTP {exc.code}{suffix}"
        ) from exc
    except urllib.error.URLError as exc:
        reason = exc.reason
        if isinstance(reason, TimeoutError):
            raise RuntimeError("Upstash API request timed out") from exc
        safe_reason = error_detail(str(reason), "", secrets)
        suffix = f": {safe_reason}" if safe_reason else ""
        raise RuntimeError(f"Upstash API request failed{suffix}") from exc
    except TimeoutError as exc:
        raise RuntimeError("Upstash API request timed out") from exc

    if isinstance(raw, bytes):
        if len(raw) > MAX_RESPONSE_BYTES:
            raise RuntimeError("Upstash API response is too large")
        try:
            text = raw.decode("utf-8")
        except UnicodeDecodeError as exc:
            raise RuntimeError("Upstash API returned invalid UTF-8") from exc
    elif isinstance(raw, str):
        if len(raw.encode("utf-8")) > MAX_RESPONSE_BYTES:
            raise RuntimeError("Upstash API response is too large")
        text = raw
    else:
        raise RuntimeError("Upstash API returned an invalid response body")

    try:
        return json.loads(text)
    except json.JSONDecodeError as exc:
        raise RuntimeError("Upstash API returned invalid JSON") from exc


def fetch_database_metadata(
    *,
    database_id: str,
    email: str,
    api_key: str,
    timeout: float,
) -> DatabaseMetadata:
    url = build_database_url(database_id)
    payload = http_get_json(url, email=email, api_key=api_key, timeout=timeout)
    return parse_database_metadata(payload)


def fetch_database_stats(
    *,
    database_id: str,
    period: str,
    email: str,
    api_key: str,
    timeout: float,
) -> Mapping[str, Any]:
    url = build_stats_url(database_id, period)
    payload = http_get_json(url, email=email, api_key=api_key, timeout=timeout)
    if not isinstance(payload, Mapping):
        raise RuntimeError("Upstash stats response must be a JSON object")
    return payload


def _safe_metadata_text(value: Any, limit: int = 120) -> str:
    if not isinstance(value, str):
        return ""
    cleaned = "".join(
        " " if (ch in "\r\n\t" or ord(ch) < 32) else ch for ch in value
    ).strip()
    if len(cleaned) > limit:
        cleaned = cleaned[:limit]
    return cleaned


def parse_database_metadata(payload: Any) -> DatabaseMetadata:
    if not isinstance(payload, Mapping):
        raise ValueError("Upstash database response must be a JSON object")
    return DatabaseMetadata(
        database_id=_safe_metadata_text(payload.get("database_id")),
        database_type=_safe_metadata_text(payload.get("database_type")),
        plan_type=_safe_metadata_text(payload.get("type")),
        state=_safe_metadata_text(payload.get("state")),
        region=_safe_metadata_text(payload.get("region")),
    )


def parse_metric_value(raw: Any) -> float | None:
    """Accept non-negative finite ints, floats and numeric strings."""
    if isinstance(raw, bool) or raw is None:
        return None
    if isinstance(raw, (int, float)):
        try:
            value = float(raw)
        except (OverflowError, ValueError):
            return None
    elif isinstance(raw, str):
        text = raw.strip()
        if not text:
            return None
        try:
            value = float(text)
        except (OverflowError, ValueError):
            return None
    else:
        return None
    if not math.isfinite(value) or value < 0:
        return None
    return 0.0 if value == 0 else value


def metric_period(scope: str, today: date) -> tuple[str, str]:
    if scope in ("daily", "current"):
        day = today.isoformat()
        return day, day
    if scope == "month_to_date":
        return today.replace(day=1).isoformat(), today.isoformat()
    raise ValueError(f"unknown metric scope: {scope}")


def parse_stats(payload: Any, today: date) -> ParseResult:
    """Map documented scalar stats fields into deterministic usage rows.

    Missing, non-numeric and negative fields are skipped and reported. Time
    series arrays are not converted into rows because their timestamp shape
    and bucket semantics are not part of the documented scalar contract.
    """
    if not isinstance(payload, Mapping):
        raise ValueError("Upstash stats response must be a JSON object")

    rows: list[UsageRow] = []
    skipped: list[str] = []
    for source_field, (metric, unit, scope) in METRIC_MAP.items():
        if source_field not in payload:
            skipped.append(f"missing field: {source_field}")
            continue
        raw_value = payload.get(source_field)
        if raw_value is None:
            skipped.append(f"missing value for field: {source_field}")
            continue
        value = parse_metric_value(raw_value)
        if value is None:
            skipped.append(
                f"rejected non-numeric or negative value for field: {source_field}"
            )
            continue
        period_start, period_end = metric_period(scope, today)
        row_hash = record_hash(
            PROVIDER,
            RESOURCE,
            metric,
            period_start,
            period_end,
            unit,
            SOURCE,
            value,
        )
        rows.append(
            UsageRow(
                provider=PROVIDER,
                resource=RESOURCE,
                metric=metric,
                period_start=period_start,
                period_end=period_end,
                value=value,
                unit=unit,
                source=SOURCE,
                record_hash=row_hash,
            )
        )

    rows.sort(key=UsageRow.sort_key)
    skipped.sort()
    return ParseResult(rows=tuple(rows), skipped=tuple(skipped))


def utc_today() -> date:
    return datetime.now(timezone.utc).date()


def raw_stats_summary(payload: Mapping[str, Any]) -> tuple[tuple[str, ...], tuple[str, ...]]:
    """Return safe scalar field names and time series point counts."""
    scalars: list[str] = []
    series: list[str] = []
    for key, value in payload.items():
        if not isinstance(key, str) or not SAFE_FIELD_RE.fullmatch(key):
            continue
        if isinstance(value, list):
            series.append(f"{key}:{len(value)}")
        elif not isinstance(value, Mapping):
            scalars.append(key)
    scalars.sort()
    series.sort()
    return tuple(scalars), tuple(series)


def sql_quote(value: str) -> str:
    if "\x00" in value:
        raise ValueError("SQL literal cannot contain a NUL byte")
    return "'" + value.replace("'", "''") + "'"


def build_insert_sql(rows: Sequence[UsageRow]) -> str:
    ordered = sorted(rows, key=UsageRow.sort_key)
    if not ordered:
        return ""
    hashes = [row.record_hash for row in ordered]
    if len(set(hashes)) != len(hashes):
        raise ValueError("duplicate record_hash in rows; refusing nondeterministic SQL")
    keys = [
        (
            row.provider,
            row.resource,
            row.metric,
            row.period_start,
            row.period_end,
            row.source,
        )
        for row in ordered
    ]
    if len(set(keys)) != len(keys):
        raise ValueError("duplicate logical snapshot key in rows; refusing ambiguous SQL")
    delete_values = [
        "    (" + ", ".join(sql_quote(value) for value in key) + ")"
        for key in sorted(set(keys))
    ]
    values: list[str] = []
    for row in ordered:
        values.append(
            "("
            + ", ".join(
                [
                    sql_quote(row.provider),
                    sql_quote(row.resource),
                    sql_quote(row.metric),
                    sql_quote(row.period_start),
                    sql_quote(row.period_end),
                    format_value(row.value),
                    sql_quote(row.unit),
                    sql_quote(row.source),
                    sql_quote(row.record_hash),
                ]
            )
            + ")"
        )
    delete_body = ",\n".join(delete_values)
    body = ",\n".join(f"    {value}" for value in values)
    # Upstash returns running snapshots for the current day and month. Repeat
    # imports replace the same logical snapshot in one transaction so a later
    # run never leaves two different values for one period, while past days and
    # other sources stay untouched.
    return (
        "BEGIN;\n"
        "DELETE FROM infra_usage_samples\n"
        "WHERE (provider, resource, metric, period_start, period_end, source) IN (\n"
        f"{delete_body}\n"
        ");\n"
        "INSERT INTO infra_usage_samples\n"
        "    (provider, resource, metric, period_start, period_end, value, unit, source, record_hash)\n"
        "VALUES\n"
        f"{body}\n"
        "ON CONFLICT (record_hash) DO NOTHING;\n"
        "COMMIT;\n"
    )


def build_psql_command(
    *,
    branch: str,
    neon_command: Sequence[str],
    target_project_id: str = "",
    psql_command: Sequence[str] | None = None,
) -> list[str]:
    if psql_command:
        return list(psql_command)
    if not branch or branch.startswith("-") or any(ch.isspace() for ch in branch):
        raise ImportInputError("--branch must be a non-empty branch name or id")
    command = [*neon_command, "psql", branch]
    if target_project_id:
        command.extend(["--project-id", target_project_id])
    command.extend(["--", "-X", "-v", "ON_ERROR_STOP=1", "-f", "-"])
    return command


def split_command(raw: str, label: str) -> list[str]:
    try:
        parts = shlex.split(raw)
    except ValueError as exc:
        raise ImportInputError(f"invalid {label}") from exc
    if not parts:
        raise ImportInputError(f"{label} must not be empty")
    return parts


def apply_sql(
    command: Sequence[str],
    sql: str,
    timeout: float,
    secrets: Iterable[str] = (),
) -> None:
    if not sql:
        return
    env = dict(os.environ)
    env["NO_COLOR"] = "1"
    # The apply process needs its own database credentials, not Upstash's.
    env.pop("UPSTASH_API_KEY", None)
    env.pop("UPSTASH_EMAIL", None)
    try:
        completed = subprocess.run(
            command,
            input=sql,
            capture_output=True,
            text=True,
            timeout=timeout,
            env=env,
            check=False,
        )
    except FileNotFoundError as exc:
        raise RuntimeError(f"psql command not found: {command[0]}") from exc
    except subprocess.TimeoutExpired as exc:
        raise RuntimeError("psql command timed out") from exc
    if completed.returncode != 0:
        detail = error_detail(completed.stderr, completed.stdout, secrets)
        suffix = f": {detail}" if detail else f" (exit {completed.returncode})"
        raise RuntimeError(f"psql apply failed{suffix}")


def format_summary(
    result: ParseResult,
    metadata: DatabaseMetadata,
    *,
    database_id: str,
    period: str,
    today: date,
    apply: bool,
    target: str,
    stats_payload: Mapping[str, Any],
) -> str:
    mode = "apply" if apply else "dry-run"
    skipped_counts: dict[str, int] = {}
    for reason in result.skipped:
        skipped_counts[reason] = skipped_counts.get(reason, 0) + 1
    lines = [
        f"mode={mode}",
        f"source={SOURCE}",
        f"provider={PROVIDER} resource={RESOURCE}",
        f"database_id={database_id}",
        f"period={period}",
    ]
    if metadata.database_id:
        lines.append(f"database_id_reported={metadata.database_id}")
    if metadata.database_type:
        lines.append(f"database_type={metadata.database_type}")
    if metadata.plan_type:
        lines.append(f"plan={metadata.plan_type}")
    if metadata.state:
        lines.append(f"state={metadata.state}")
    if metadata.region:
        lines.append(f"region={metadata.region}")
    lines.extend(
        [
            f"as_of={today.isoformat()}",
            f"rows={len(result.rows)} skipped={len(result.skipped)}",
            f"target={target}",
        ]
    )
    for row in sorted(result.rows, key=UsageRow.sort_key):
        lines.append(
            "row "
            f"{row.period_start}..{row.period_end} "
            f"{row.metric}={format_value(row.value)} unit={row.unit} "
            f"hash={row.record_hash}"
        )
    for reason, count in sorted(skipped_counts.items()):
        lines.append(f"skipped_count={count} reason={reason}")
    scalars, series = raw_stats_summary(stats_payload)
    lines.append(
        "raw_scalar_fields=" + (",".join(scalars) if scalars else "none")
    )
    lines.append(
        "raw_series_fields=" + (",".join(series) if series else "none")
    )
    return "\n".join(lines)


def build_parser() -> argparse.ArgumentParser:
    parser = argparse.ArgumentParser(
        description=(
            "Import Upstash Redis usage into infra_usage_samples. "
            "Dry-run by default; pass --apply to insert idempotently."
        ),
        epilog=(
            "Authentication reads UPSTASH_EMAIL and UPSTASH_API_KEY from the "
            "environment only. The database metadata request passes "
            "credentials=hide. Apply runs `neon psql <branch> -- ...` unless "
            "--psql-command overrides the target."
        ),
        formatter_class=argparse.RawDescriptionHelpFormatter,
    )
    parser.add_argument(
        "--database-id",
        default=os.environ.get("UPSTASH_DATABASE_ID", ""),
        help="Upstash Redis database id (default: UPSTASH_DATABASE_ID)",
    )
    parser.add_argument(
        "--period",
        default=DEFAULT_PERIOD,
        help=(
            "Upstash stats period: 1h, 3h, 12h, 1d, 3d, 7d or 30d "
            "(default: 1d)"
        ),
    )
    parser.add_argument(
        "--allow-30d-period",
        action="store_true",
        help="Allow --period 30d (requires Upstash Pro or Production Pack)",
    )
    parser.add_argument(
        "--apply",
        action="store_true",
        help="Execute the inserts instead of printing the dry-run summary",
    )
    parser.add_argument(
        "--branch",
        default="production",
        help="Neon branch for `neon psql` (default: production)",
    )
    parser.add_argument(
        "--target-project-id",
        default="",
        help="Optional Neon project id passed to `neon psql --project-id`",
    )
    parser.add_argument(
        "--neon-command",
        default="neon",
        help="Neon CLI executable or command prefix (default: neon)",
    )
    parser.add_argument(
        "--psql-command",
        default="",
        help=(
            "Override apply command with a psql-compatible command that reads SQL "
            "from stdin. Parsed with shell quoting; no shell expansion is performed."
        ),
    )
    parser.add_argument(
        "--timeout",
        type=float,
        default=60.0,
        help="Per-request timeout in seconds (default: 60)",
    )
    return parser


def main(argv: Sequence[str] | None = None) -> int:
    parser = build_parser()
    args = parser.parse_args(argv)
    try:
        database_id = normalize_database_id(
            args.database_id or os.environ.get("UPSTASH_DATABASE_ID", "")
        )
        period = normalize_period(args.period, allow_30d=bool(args.allow_30d_period))
        if not math.isfinite(args.timeout) or args.timeout <= 0:
            raise ImportInputError("--timeout must be a positive number")
        neon_command = split_command(args.neon_command, "--neon-command")
        target_project_id = args.target_project_id.strip()
        if target_project_id:
            if not DATABASE_ID_RE.fullmatch(target_project_id):
                raise ImportInputError(
                    "--target-project-id must match [A-Za-z0-9_-] and be 1-128 characters"
                )
        psql_command = (
            split_command(args.psql_command, "--psql-command")
            if args.psql_command.strip()
            else None
        )
        psql_argv = build_psql_command(
            branch=args.branch,
            neon_command=neon_command,
            target_project_id=target_project_id,
            psql_command=psql_command,
        )
        email, api_key = load_credentials()
    except ImportInputError as exc:
        print(f"error: {exc}", file=sys.stderr)
        return 2

    if psql_command is not None:
        target = "custom psql command"
    else:
        target = f"neon psql {args.branch}"
    try:
        metadata = fetch_database_metadata(
            database_id=database_id,
            email=email,
            api_key=api_key,
            timeout=args.timeout,
        )
        stats_payload = fetch_database_stats(
            database_id=database_id,
            period=period,
            email=email,
            api_key=api_key,
            timeout=args.timeout,
        )
        today = utc_today()
        result = parse_stats(stats_payload, today)
        summary = format_summary(
            result,
            metadata,
            database_id=database_id,
            period=period,
            today=today,
            apply=bool(args.apply),
            target=target,
            stats_payload=stats_payload,
        )
        print(redact_sensitive(summary, (email, api_key, basic_auth_header(email, api_key))))
        if args.apply:
            sql = build_insert_sql(result.rows)
            if not result.rows:
                print("apply: no rows to insert")
                return 0
            apply_sql(psql_argv, sql, args.timeout)
            print(f"apply: sent {len(result.rows)} row(s) to {target}")
        else:
            print(f"dry-run: {len(result.rows)} row(s) ready; pass --apply to insert")
        return 0
    except (ImportInputError, ValueError, RuntimeError) as exc:
        safe = redact_sensitive(
            str(exc), (email, api_key, basic_auth_header(email, api_key))
        )
        print(f"error: {safe}", file=sys.stderr)
        return 1


if __name__ == "__main__":
    raise SystemExit(main())
