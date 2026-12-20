import base64
import contextlib
import importlib.util
import io
import json
import os
import pathlib
import sqlite3
import subprocess
import unittest
import urllib.error
import urllib.parse
from datetime import date
from unittest import mock

MODULE_PATH = pathlib.Path(__file__).with_name("import_upstash_usage.py")
SPEC = importlib.util.spec_from_file_location("import_upstash_usage", MODULE_PATH)
IMPORTER = importlib.util.module_from_spec(SPEC)
SPEC.loader.exec_module(IMPORTER)

TODAY = date(2026, 12, 19)
DATABASE_ID = "96ad0856-03b1-4ee7-9666-e81abd0349e1"
EMAIL = "owner@example.com"
API_KEY = "upstash-secret-api-key-value"
AUTH_TOKEN = base64.b64encode(f"{EMAIL}:{API_KEY}".encode()).decode("ascii")


class FakeResponse:
    def __init__(self, payload, raw=False):
        if raw:
            self.data = payload if isinstance(payload, bytes) else payload.encode()
        else:
            self.data = json.dumps(payload).encode()

    def read(self, size=-1):
        if size is None or size < 0:
            return self.data
        return self.data[:size]

    def __enter__(self):
        return self

    def __exit__(self, *args):
        return False


def sample_stats():
    return {
        "daily_net_commands": 12345,
        "daily_read_requests": "12000",
        "daily_write_requests": 345.0,
        "dailybandwidth": 50444740913,
        "total_monthly_requests": 500000,
        "total_monthly_read_requests": "480000",
        "total_monthly_write_requests": 20000,
        "total_monthly_bandwidth": "1073741824",
        "total_monthly_storage": 2048,
        "current_storage": 4096,
        "total_monthly_billing": 12.5,
        "dailyrequests": [
            {"x": "2026-12-18 00:00:00 +0000 UTC", "y": 7},
            {"x": "2026-12-19 00:00:00 +0000 UTC", "y": 9},
        ],
        "dailybilling": [{"x": "2026-12-19 00:00:00 +0000 UTC", "y": 0.25}],
        "bandwidths": [{"x": "2026-12-19 00:00:00 +0000 UTC", "y": 10}],
        "days": ["Friday", "Saturday"],
        "queue_optimized": False,
        "command_counts": [
            {"metric_identifier": "EXISTS", "data_points": []},
        ],
    }


def sample_metadata():
    return {
        "database_id": DATABASE_ID,
        "database_name": "MyRedis",
        "database_type": "Pay as You Go",
        "type": "payg",
        "state": "active",
        "region": "us-east-1",
        "endpoint": "example-endpoint",
        "user_email": "private-owner@example.com",
        "password": "database-password-leak",
        "rest_token": "rest-token-leak",
        "read_only_rest_token": "read-only-token-leak",
    }


def base_env(**extra):
    env = {
        "UPSTASH_EMAIL": EMAIL,
        "UPSTASH_API_KEY": API_KEY,
        "UPSTASH_DATABASE_ID": DATABASE_ID,
    }
    env.update(extra)
    return env


class HashParityTest(unittest.TestCase):
    def test_record_hash_matches_go_vectors(self):
        vectors = [
            (
                (
                    "neon",
                    "postgres",
                    "compute_cu_seconds",
                    "2026-12-14",
                    "2026-12-15",
                    "cu_seconds",
                    "neon_consumption_history_v2",
                    84.0,
                ),
                "c29f3478126e9b07b89a5bdb0eac6f85",
            ),
            (
                (
                    "upstash",
                    "redis",
                    "daily_net_commands",
                    "2026-12-19",
                    "2026-12-19",
                    "commands",
                    "upstash_developer_api",
                    12345.0,
                ),
                "8096dbf2475114fad3bce00d900016b8",
            ),
            (
                (
                    "upstash",
                    "redis",
                    "daily_bandwidth_bytes",
                    "2026-12-19",
                    "2026-12-19",
                    "bytes",
                    "upstash_developer_api",
                    50444740913.0,
                ),
                "1a681f25fcb7eecea9ae43603b0ec6ad",
            ),
            (
                (
                    "upstash",
                    "redis",
                    "month_to_date_requests",
                    "2026-12-01",
                    "2026-12-19",
                    "requests",
                    "upstash_developer_api",
                    500000.0,
                ),
                "d83925a21613f02858fa3e8d98d3a79f",
            ),
            (
                (
                    "upstash",
                    "redis",
                    "month_to_date_billing_usd",
                    "2026-12-01",
                    "2026-12-19",
                    "USD",
                    "upstash_developer_api",
                    12.5,
                ),
                "96e7543e5c2643335de7d1f538850de2",
            ),
            (
                (
                    "upstash",
                    "redis",
                    "current_storage_bytes",
                    "2026-12-19",
                    "2026-12-19",
                    "bytes",
                    "upstash_developer_api",
                    2048.0,
                ),
                "3f41ed9830fc14f59e952e085d485338",
            ),
        ]
        for parts, expected in vectors:
            with self.subTest(expected=expected):
                self.assertEqual(IMPORTER.record_hash(*parts), expected)
                self.assertEqual(IMPORTER.format_value(parts[-1]), f"{parts[-1]:.6f}")

    def test_hash_lowercases_provider_and_uses_nul_separator(self):
        upper = IMPORTER.record_hash(
            "Upstash",
            "redis",
            "daily_net_commands",
            "2026-12-19",
            "2026-12-19",
            "commands",
            "upstash_developer_api",
            12345.0,
        )
        self.assertEqual(upper, "8096dbf2475114fad3bce00d900016b8")

    def test_boundary_hash_parts_do_not_run_together(self):
        first = IMPORTER.hash_infra_record(("ab", "c"))
        second = IMPORTER.hash_infra_record(("a", "bc"))
        self.assertNotEqual(first, second)

    def test_value_change_changes_snapshot_hash(self):
        first = IMPORTER.record_hash(
            "upstash",
            "redis",
            "month_to_date_requests",
            "2026-12-01",
            "2026-12-19",
            "requests",
            "upstash_developer_api",
            500000.0,
        )
        second = IMPORTER.record_hash(
            "upstash",
            "redis",
            "month_to_date_requests",
            "2026-12-01",
            "2026-12-19",
            "requests",
            "upstash_developer_api",
            500001.0,
        )
        self.assertNotEqual(first, second)


class MetricMappingTest(unittest.TestCase):
    def test_metric_mapping_contract(self):
        self.assertEqual(
            IMPORTER.METRIC_MAP,
            {
                "daily_net_commands": ("daily_net_commands", "commands", "daily"),
                "daily_read_requests": (
                    "daily_read_requests",
                    "requests",
                    "daily",
                ),
                "daily_write_requests": (
                    "daily_write_requests",
                    "requests",
                    "daily",
                ),
                "dailybandwidth": ("daily_bandwidth_bytes", "bytes", "daily"),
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
                "current_storage": ("current_storage_bytes", "bytes", "current"),
            },
        )

    def test_parse_stats_maps_scalars_and_periods(self):
        result = IMPORTER.parse_stats(sample_stats(), TODAY)
        self.assertEqual(result.skipped, ())
        self.assertEqual(len(result.rows), 11)
        by_metric = {row.metric: row for row in result.rows}

        daily = by_metric["daily_net_commands"]
        self.assertEqual(daily.value, 12345.0)
        self.assertEqual(daily.unit, "commands")
        self.assertEqual(daily.period_start, "2026-12-19")
        self.assertEqual(daily.period_end, "2026-12-19")
        self.assertEqual(by_metric["daily_read_requests"].value, 12000.0)
        self.assertEqual(by_metric["daily_read_requests"].unit, "requests")
        self.assertEqual(by_metric["daily_write_requests"].value, 345.0)
        self.assertEqual(by_metric["daily_bandwidth_bytes"].value, 50444740913.0)
        self.assertEqual(by_metric["daily_bandwidth_bytes"].unit, "bytes")

        monthly = by_metric["month_to_date_requests"]
        self.assertEqual(monthly.value, 500000.0)
        self.assertEqual(monthly.unit, "requests")
        self.assertEqual(monthly.period_start, "2026-12-01")
        self.assertEqual(monthly.period_end, "2026-12-19")
        self.assertEqual(by_metric["month_to_date_read_requests"].value, 480000.0)
        self.assertEqual(by_metric["month_to_date_write_requests"].value, 20000.0)
        self.assertEqual(
            by_metric["month_to_date_bandwidth_bytes"].value, 1073741824.0
        )
        self.assertEqual(by_metric["month_to_date_storage_bytes"].value, 2048.0)
        billing = by_metric["month_to_date_billing_usd"]
        self.assertEqual(billing.value, 12.5)
        self.assertEqual(billing.unit, "USD")
        self.assertEqual(billing.period_start, "2026-12-01")
        self.assertEqual(billing.period_end, "2026-12-19")

        current = by_metric["current_storage_bytes"]
        self.assertEqual(current.value, 4096.0)
        self.assertEqual(current.unit, "bytes")
        self.assertEqual(current.period_start, "2026-12-19")
        self.assertEqual(current.period_end, "2026-12-19")

        for row in result.rows:
            self.assertEqual(row.provider, "upstash")
            self.assertEqual(row.resource, "redis")
            self.assertEqual(row.source, "upstash_developer_api")
            self.assertEqual(
                row.record_hash,
                IMPORTER.record_hash(
                    row.provider,
                    row.resource,
                    row.metric,
                    row.period_start,
                    row.period_end,
                    row.unit,
                    row.source,
                    row.value,
                ),
            )
        self.assertEqual(
            result.rows,
            tuple(sorted(result.rows, key=IMPORTER.UsageRow.sort_key)),
        )

    def test_snapshot_metrics_are_named_and_separated_from_daily_additive(self):
        result = IMPORTER.parse_stats(sample_stats(), TODAY)
        metrics = {row.metric: row for row in result.rows}
        daily_metrics = {
            metric
            for _field, (metric, _unit, scope) in IMPORTER.METRIC_MAP.items()
            if scope == "daily"
        }
        month_metrics = {
            metric
            for _field, (metric, _unit, scope) in IMPORTER.METRIC_MAP.items()
            if scope == "month_to_date"
        }
        self.assertTrue(daily_metrics.isdisjoint(month_metrics))
        for metric in month_metrics:
            self.assertTrue(metric.startswith("month_to_date_"))
            self.assertEqual(metrics[metric].period_start, "2026-12-01")
            self.assertEqual(metrics[metric].period_end, "2026-12-19")
        for metric in daily_metrics:
            if metric == "daily_bandwidth_bytes":
                self.assertEqual(metrics[metric].unit, "bytes")
            else:
                self.assertEqual(metrics[metric].period_start, "2026-12-19")
                self.assertEqual(metrics[metric].period_end, "2026-12-19")
        self.assertEqual(metrics["month_to_date_billing_usd"].unit, "USD")

    def test_month_boundary_periods(self):
        payload = {"daily_net_commands": 5, "total_monthly_requests": 9}
        first = IMPORTER.parse_stats(payload, date(2026, 12, 1))
        rows = {row.metric: row for row in first.rows}
        self.assertEqual(rows["month_to_date_requests"].period_start, "2026-12-01")
        self.assertEqual(rows["month_to_date_requests"].period_end, "2026-12-01")
        last = IMPORTER.parse_stats(payload, date(2026, 1, 31))
        rows = {row.metric: row for row in last.rows}
        self.assertEqual(rows["month_to_date_requests"].period_start, "2026-01-01")
        self.assertEqual(rows["month_to_date_requests"].period_end, "2026-01-31")
        self.assertEqual(rows["daily_net_commands"].period_start, "2026-01-31")

    def test_missing_fields_are_skipped_without_crashing(self):
        result = IMPORTER.parse_stats({"daily_net_commands": 7}, TODAY)
        self.assertEqual(len(result.rows), 1)
        self.assertEqual(result.rows[0].metric, "daily_net_commands")
        self.assertEqual(len(result.skipped), 10)
        self.assertIn("missing field: total_monthly_billing", result.skipped)
        empty = IMPORTER.parse_stats({}, TODAY)
        self.assertEqual(empty.rows, ())
        self.assertEqual(len(empty.skipped), 11)

    def test_invalid_and_negative_values_are_rejected(self):
        payload = {
            "daily_net_commands": -1,
            "daily_read_requests": "-2",
            "daily_write_requests": True,
            "dailybandwidth": "NaN",
            "total_monthly_requests": "inf",
            "total_monthly_read_requests": " 480000 ",
            "total_monthly_write_requests": None,
            "total_monthly_bandwidth": [],
            "total_monthly_storage": {},
            "total_monthly_billing": -0.01,
            "current_storage": "",
        }
        result = IMPORTER.parse_stats(payload, TODAY)
        self.assertEqual([row.metric for row in result.rows], ["month_to_date_read_requests"])
        self.assertEqual(result.rows[0].value, 480000.0)
        self.assertEqual(len(result.skipped), 10)
        joined = "\n".join(result.skipped)
        self.assertIn("rejected non-numeric or negative value for field: daily_net_commands", joined)
        self.assertIn("missing value for field: total_monthly_write_requests", joined)
        self.assertIn("rejected non-numeric or negative value for field: total_monthly_billing", joined)

    def test_parse_metric_value_accepts_numeric_forms_and_rejects_bad_values(self):
        self.assertEqual(IMPORTER.parse_metric_value(0), 0.0)
        self.assertEqual(IMPORTER.parse_metric_value(-0.0), 0.0)
        self.assertEqual(IMPORTER.parse_metric_value(" 12.5 "), 12.5)
        self.assertEqual(IMPORTER.parse_metric_value(3), 3.0)
        for bad in (None, True, False, -1, "-0.1", "NaN", "Infinity", "", "abc", [], {}, float("inf")):
            with self.subTest(bad=bad):
                self.assertIsNone(IMPORTER.parse_metric_value(bad))

    def test_non_object_stats_payload_raises(self):
        with self.assertRaises(ValueError):
            IMPORTER.parse_stats([], TODAY)
        with self.assertRaises(ValueError):
            IMPORTER.parse_stats(None, TODAY)

    def test_field_order_does_not_change_rows_or_sql(self):
        original = IMPORTER.parse_stats(sample_stats(), TODAY)
        payload = dict(reversed(list(sample_stats().items())))
        reordered = IMPORTER.parse_stats(payload, TODAY)
        self.assertEqual(original.rows, reordered.rows)
        self.assertEqual(
            IMPORTER.build_insert_sql(original.rows),
            IMPORTER.build_insert_sql(reordered.rows),
        )


class SqlTest(unittest.TestCase):
    def test_insert_sql_replaces_same_day_snapshot_and_is_idempotent(self):
        result = IMPORTER.parse_stats(sample_stats(), TODAY)
        sql = IMPORTER.build_insert_sql(result.rows)
        self.assertEqual(sql, IMPORTER.build_insert_sql(list(reversed(result.rows))))
        self.assertIn("DELETE FROM infra_usage_samples", sql)
        self.assertIn("ON CONFLICT (record_hash) DO NOTHING", sql)
        self.assertNotIn("infra_billing_records", sql)
        self.assertTrue(sql.startswith("BEGIN;\n"))
        self.assertTrue(sql.endswith("COMMIT;\n"))

        conn = sqlite3.connect(":memory:")
        try:
            conn.execute(
                """
                CREATE TABLE infra_usage_samples (
                    id INTEGER PRIMARY KEY AUTOINCREMENT,
                    provider TEXT NOT NULL,
                    resource TEXT NOT NULL,
                    metric TEXT NOT NULL,
                    period_start TEXT NOT NULL,
                    period_end TEXT NOT NULL,
                    value REAL NOT NULL DEFAULT 0,
                    unit TEXT NOT NULL DEFAULT '',
                    source TEXT NOT NULL DEFAULT '',
                    record_hash TEXT NOT NULL UNIQUE,
                    imported_at INTEGER NOT NULL DEFAULT 0
                )
                """
            )
            conn.executescript(sql)
            first = conn.execute(
                "SELECT COUNT(*), SUM(value) FROM infra_usage_samples"
            ).fetchone()
            conn.executescript(sql)
            second = conn.execute(
                "SELECT COUNT(*), SUM(value) FROM infra_usage_samples"
            ).fetchone()
            self.assertEqual(first, second)
            self.assertEqual(first[0], 11)

            monthly = conn.execute(
                "SELECT value FROM infra_usage_samples WHERE metric = ?",
                ("month_to_date_billing_usd",),
            ).fetchone()
            self.assertEqual(monthly[0], 12.5)

            # A later run replaces the same logical snapshot rather than
            # leaving two values for one period.
            kept_hash = next(
                row.record_hash
                for row in result.rows
                if row.metric == "month_to_date_billing_usd"
            )
            conn.execute(
                "UPDATE infra_usage_samples SET value = 999 WHERE record_hash = ?",
                (kept_hash,),
            )
            conn.commit()
            conn.executescript(sql)
            row = conn.execute(
                "SELECT value FROM infra_usage_samples WHERE record_hash = ?",
                (kept_hash,),
            ).fetchone()
            self.assertEqual(row[0], 12.5)

            # Past periods and rows from another source are not deleted.
            conn.execute(
                """
                INSERT INTO infra_usage_samples
                  (provider, resource, metric, period_start, period_end, value, unit, source, record_hash)
                VALUES
                  ('upstash', 'redis', 'month_to_date_billing_usd',
                   '2026-12-01', '2026-12-18', 10.0, 'USD', 'upstash_developer_api', 'historical-hash'),
                  ('upstash', 'redis', 'month_to_date_billing_usd',
                   '2026-12-01', '2026-12-19', 11.0, 'USD', 'operator_manual', 'manual-hash')
                """
            )
            conn.commit()
            conn.executescript(sql)
            rows = dict(
                conn.execute(
                    "SELECT record_hash, value FROM infra_usage_samples WHERE record_hash IN (?, ?)",
                    ("historical-hash", "manual-hash"),
                ).fetchall()
            )
            self.assertEqual(rows, {"historical-hash": 10.0, "manual-hash": 11.0})
            self.assertEqual(
                conn.execute("SELECT COUNT(*) FROM infra_usage_samples").fetchone()[0],
                13,
            )
        finally:
            conn.close()

    def test_empty_sql_is_empty(self):
        self.assertEqual(IMPORTER.build_insert_sql([]), "")

    def test_sql_quotes_strings(self):
        self.assertEqual(IMPORTER.sql_quote("o'hare"), "'o''hare'")
        with self.assertRaises(ValueError):
            IMPORTER.sql_quote("bad\x00value")

    def test_duplicate_record_hash_is_rejected(self):
        result = IMPORTER.parse_stats(sample_stats(), TODAY)
        duplicate = result.rows + (result.rows[0],)
        with self.assertRaises(ValueError):
            IMPORTER.build_insert_sql(duplicate)


class HttpAndRedactionTest(unittest.TestCase):
    def test_urls_include_credentials_hide_and_period(self):
        database_url = IMPORTER.build_database_url(DATABASE_ID)
        parsed = urllib.parse.urlparse(database_url)
        self.assertEqual(parsed.scheme, "https")
        self.assertEqual(parsed.netloc, "api.upstash.com")
        self.assertEqual(parsed.path, f"/v2/redis/database/{DATABASE_ID}")
        self.assertEqual(urllib.parse.parse_qs(parsed.query), {"credentials": ["hide"]})
        stats_url = IMPORTER.build_stats_url(DATABASE_ID, "7d")
        parsed_stats = urllib.parse.urlparse(stats_url)
        self.assertEqual(parsed_stats.path, f"/v2/redis/stats/{DATABASE_ID}")
        self.assertEqual(urllib.parse.parse_qs(parsed_stats.query), {"period": ["7d"]})
        with self.assertRaises(IMPORTER.ImportInputError):
            IMPORTER.build_database_url("../other")
        with self.assertRaises(IMPORTER.ImportInputError):
            IMPORTER.build_stats_url(DATABASE_ID, "2d")

    def test_fetch_metadata_and_stats_send_basic_auth_without_url_secrets(self):
        seen = []

        def fake_urlopen(request, timeout):
            seen.append((request, timeout))
            if "/database/" in request.full_url:
                return FakeResponse(sample_metadata())
            return FakeResponse(sample_stats())

        with mock.patch.object(IMPORTER, "urlopen", side_effect=fake_urlopen):
            metadata = IMPORTER.fetch_database_metadata(
                database_id=DATABASE_ID, email=EMAIL, api_key=API_KEY, timeout=12
            )
            stats = IMPORTER.fetch_database_stats(
                database_id=DATABASE_ID,
                period="7d",
                email=EMAIL,
                api_key=API_KEY,
                timeout=12,
            )

        self.assertEqual(metadata.database_type, "Pay as You Go")
        self.assertEqual(metadata.plan_type, "payg")
        self.assertEqual(metadata.state, "active")
        self.assertEqual(metadata.region, "us-east-1")
        self.assertEqual(metadata.database_id, DATABASE_ID)
        self.assertEqual(stats["daily_net_commands"], 12345)
        self.assertEqual(len(seen), 2)
        for request, timeout in seen:
            self.assertEqual(request.get_method(), "GET")
            self.assertEqual(timeout, 12)
            self.assertEqual(
                request.get_header("Authorization"),
                f"Basic {AUTH_TOKEN}",
            )
            self.assertEqual(request.get_header("Accept"), "application/json")
            for secret in (EMAIL, API_KEY, AUTH_TOKEN):
                self.assertNotIn(secret, request.full_url)
        db_url = urllib.parse.urlparse(seen[0][0].full_url)
        self.assertEqual(urllib.parse.parse_qs(db_url.query), {"credentials": ["hide"]})
        stats_url = urllib.parse.urlparse(seen[1][0].full_url)
        self.assertEqual(urllib.parse.parse_qs(stats_url.query), {"period": ["7d"]})

    def test_metadata_parser_ignores_credentials_and_owner_email(self):
        metadata = IMPORTER.parse_database_metadata(sample_metadata())
        rendered = repr(metadata)
        self.assertNotIn("private-owner@example.com", rendered)
        self.assertNotIn("database-password-leak", rendered)
        self.assertNotIn("rest-token-leak", rendered)
        self.assertNotIn("read-only-token-leak", rendered)
        with self.assertRaises(ValueError):
            IMPORTER.parse_database_metadata([])

    def test_http_error_and_url_error_redact_sensitive_details(self):
        body = (
            f"bad auth {EMAIL} {API_KEY} Authorization: Basic {AUTH_TOKEN} "
            "password=hunter2"
        ).encode()

        def raising_urlopen(request, timeout):
            raise urllib.error.HTTPError(
                request.full_url, 401, "Unauthorized", {}, io.BytesIO(body)
            )

        with mock.patch.object(IMPORTER, "urlopen", side_effect=raising_urlopen):
            with self.assertRaises(RuntimeError) as caught:
                IMPORTER.http_get_json(
                    IMPORTER.build_stats_url(DATABASE_ID, "1d"),
                    email=EMAIL,
                    api_key=API_KEY,
                    timeout=5,
                )
        message = str(caught.exception)
        self.assertIn("HTTP 401", message)
        self.assertIn("[REDACTED]", message)
        for secret in (EMAIL, API_KEY, AUTH_TOKEN, "hunter2", "Basic " + AUTH_TOKEN):
            self.assertNotIn(secret, message)

        def url_error(request, timeout):
            raise urllib.error.URLError(
                f"failed for {EMAIL} with key {API_KEY} and Basic {AUTH_TOKEN}"
            )

        with mock.patch.object(IMPORTER, "urlopen", side_effect=url_error):
            with self.assertRaises(RuntimeError) as caught:
                IMPORTER.http_get_json(
                    IMPORTER.build_stats_url(DATABASE_ID, "1d"),
                    email=EMAIL,
                    api_key=API_KEY,
                    timeout=5,
                )
        message = str(caught.exception)
        for secret in (EMAIL, API_KEY, AUTH_TOKEN):
            self.assertNotIn(secret, message)

        def timeout_urlopen(request, timeout):
            raise TimeoutError("timed out")

        with mock.patch.object(IMPORTER, "urlopen", side_effect=timeout_urlopen):
            with self.assertRaises(RuntimeError) as caught:
                IMPORTER.http_get_json(
                    IMPORTER.build_stats_url(DATABASE_ID, "1d"),
                    email=EMAIL,
                    api_key=API_KEY,
                    timeout=5,
                )
        self.assertIn("timed out", str(caught.exception))

    def test_invalid_json_and_non_object_stats_responses_raise_safely(self):
        with mock.patch.object(
            IMPORTER, "urlopen", return_value=FakeResponse(b"<html>not json", raw=True)
        ):
            with self.assertRaises(RuntimeError) as caught:
                IMPORTER.http_get_json(
                    IMPORTER.build_stats_url(DATABASE_ID, "1d"),
                    email=EMAIL,
                    api_key=API_KEY,
                    timeout=5,
                )
        self.assertIn("invalid JSON", str(caught.exception))
        self.assertNotIn("not json", str(caught.exception))

        with mock.patch.object(
            IMPORTER, "urlopen", return_value=FakeResponse([], raw=False)
        ):
            with self.assertRaises(RuntimeError):
                IMPORTER.fetch_database_stats(
                    database_id=DATABASE_ID,
                    period="1d",
                    email=EMAIL,
                    api_key=API_KEY,
                    timeout=5,
                )

    def test_redaction_hides_tokens_and_connection_strings(self):
        text = (
            f"authorization: Bearer topsecret postgres://u:p@host/db "
            f"password=hunter2 tokenvalue {EMAIL} {API_KEY} "
            f"Authorization: Basic {AUTH_TOKEN} ?api_key=extra"
        )
        with mock.patch.dict(os.environ, base_env(), clear=False):
            safe = IMPORTER.redact_sensitive(text, ["tokenvalue"])
        for secret in (
            "topsecret",
            "u:p@host",
            "hunter2",
            "tokenvalue",
            EMAIL,
            API_KEY,
            AUTH_TOKEN,
            "extra",
        ):
            self.assertNotIn(secret, safe)
        self.assertIn("[REDACTED]", safe)

    def test_apply_error_redacts_credentials_and_removes_upstash_env(self):
        fake_fail = subprocess.CompletedProcess(
            args=["psql"],
            returncode=1,
            stdout="",
            stderr=(
                f"could not connect postgres://u:secret@host/db {API_KEY} "
                f"Authorization: Basic {AUTH_TOKEN}"
            ),
        )
        with mock.patch.dict(os.environ, base_env(), clear=False):
            with mock.patch.object(IMPORTER.subprocess, "run", return_value=fake_fail):
                with self.assertRaises(RuntimeError) as caught:
                    IMPORTER.apply_sql(["psql"], "select 1;", 5)
        message = str(caught.exception)
        self.assertIn("[REDACTED]", message)
        for secret in ("u:secret", API_KEY, AUTH_TOKEN, EMAIL):
            self.assertNotIn(secret, message)

        fake_ok = subprocess.CompletedProcess(
            args=["psql"], returncode=0, stdout="", stderr=""
        )
        with mock.patch.dict(os.environ, base_env(), clear=False):
            with mock.patch.object(
                IMPORTER.subprocess, "run", return_value=fake_ok
            ) as run:
                IMPORTER.apply_sql(["psql"], "select 1;", 5)
        env = run.call_args.kwargs["env"]
        self.assertNotIn("UPSTASH_API_KEY", env)
        self.assertNotIn("UPSTASH_EMAIL", env)
        self.assertEqual(run.call_args.kwargs["input"], "select 1;")
        self.assertEqual(run.call_args.kwargs["timeout"], 5)


class InputAndMainTest(unittest.TestCase):
    def test_input_validation(self):
        self.assertEqual(IMPORTER.normalize_database_id(f"  {DATABASE_ID}  "), DATABASE_ID)
        for bad in ("", "bad id", "bad/id", "../x"):
            with self.subTest(bad=bad):
                with self.assertRaises(IMPORTER.ImportInputError):
                    IMPORTER.normalize_database_id(bad)
        for period in IMPORTER.ALLOWED_PERIODS:
            with self.subTest(period=period):
                self.assertEqual(
                    IMPORTER.normalize_period(period, allow_30d=True), period
                )
        self.assertEqual(IMPORTER.normalize_period("1d"), "1d")
        with self.assertRaises(IMPORTER.ImportInputError):
            IMPORTER.normalize_period("30d")
        with self.assertRaises(IMPORTER.ImportInputError):
            IMPORTER.normalize_period("2d")
        with mock.patch.dict(os.environ, {}, clear=True):
            with self.assertRaises(IMPORTER.ImportInputError):
                IMPORTER.load_credentials()
        with mock.patch.dict(
            os.environ,
            {"UPSTASH_EMAIL": "bad:email", "UPSTASH_API_KEY": "key"},
            clear=True,
        ):
            with self.assertRaises(IMPORTER.ImportInputError):
                IMPORTER.load_credentials()
        with mock.patch.dict(
            os.environ,
            {"UPSTASH_EMAIL": "owner@example.com", "UPSTASH_API_KEY": "line\nbreak"},
            clear=True,
        ):
            with self.assertRaises(IMPORTER.ImportInputError):
                IMPORTER.load_credentials()

    def test_psql_command_defaults_and_override(self):
        default = IMPORTER.build_psql_command(
            branch="production", neon_command=["neon"]
        )
        self.assertEqual(
            default,
            [
                "neon",
                "psql",
                "production",
                "--",
                "-X",
                "-v",
                "ON_ERROR_STOP=1",
                "-f",
                "-",
            ],
        )
        targeted = IMPORTER.build_psql_command(
            branch="production",
            neon_command=["neon"],
            target_project_id="wispy-dew-74896361",
        )
        self.assertIn("--project-id", targeted)
        self.assertIn("wispy-dew-74896361", targeted)
        custom = IMPORTER.build_psql_command(
            branch="production", neon_command=["neon"], psql_command=["psql"]
        )
        self.assertEqual(custom, ["psql"])
        with self.assertRaises(IMPORTER.ImportInputError):
            IMPORTER.build_psql_command(branch="-bad", neon_command=["neon"])

    def test_main_dry_run_and_apply(self):
        with mock.patch.dict(os.environ, base_env(), clear=False):
            with mock.patch.object(
                IMPORTER, "fetch_database_metadata", return_value=IMPORTER.parse_database_metadata(sample_metadata())
            ) as fetch_meta:
                with mock.patch.object(
                    IMPORTER, "fetch_database_stats", return_value=sample_stats()
                ) as fetch_stats:
                    with mock.patch.object(
                        IMPORTER, "utc_today", return_value=TODAY
                    ):
                        out = io.StringIO()
                        with contextlib.redirect_stdout(out):
                            code = IMPORTER.main([])
                    self.assertEqual(code, 0)
                    text = out.getvalue()
                    self.assertIn("mode=dry-run", text)
                    self.assertIn("provider=upstash resource=redis", text)
                    self.assertIn("database_type=Pay as You Go", text)
                    self.assertIn("plan=payg", text)
                    self.assertIn("state=active", text)
                    self.assertIn("period=1d", text)
                    self.assertIn("as_of=2026-12-19", text)
                    self.assertIn("rows=11 skipped=0", text)
                    self.assertIn("month_to_date_billing_usd=12.500000 unit=USD", text)
                    self.assertIn("raw_series_fields=", text)
                    self.assertIn("dailyrequests:2", text)
                    self.assertNotIn(EMAIL, text)
                    self.assertNotIn(API_KEY, text)
                    self.assertNotIn(AUTH_TOKEN, text)
                    self.assertNotIn("private-owner@example.com", text)
                    self.assertNotIn("database-password-leak", text)
                    self.assertNotIn("rest-token-leak", text)
                    fetch_meta.assert_called_once_with(
                        database_id=DATABASE_ID,
                        email=EMAIL,
                        api_key=API_KEY,
                        timeout=60.0,
                    )
                    fetch_stats.assert_called_once_with(
                        database_id=DATABASE_ID,
                        period="1d",
                        email=EMAIL,
                        api_key=API_KEY,
                        timeout=60.0,
                    )

            with mock.patch.object(
                IMPORTER, "fetch_database_metadata", return_value=IMPORTER.DatabaseMetadata()
            ):
                with mock.patch.object(
                    IMPORTER, "fetch_database_stats", return_value=sample_stats()
                ):
                    with mock.patch.object(
                        IMPORTER, "utc_today", return_value=TODAY
                    ):
                        with mock.patch.object(IMPORTER, "apply_sql") as apply:
                            out = io.StringIO()
                            with contextlib.redirect_stdout(out):
                                code = IMPORTER.main(["--apply"])
                            self.assertEqual(code, 0)
                            self.assertIn("mode=apply", out.getvalue())
                            apply.assert_called_once()
                            command, sql, timeout = apply.call_args.args
                            self.assertEqual(
                                command, ["neon", "psql", "production", "--", "-X", "-v", "ON_ERROR_STOP=1", "-f", "-"]
                            )
                            self.assertEqual(timeout, 60.0)
                            self.assertIn("ON CONFLICT (record_hash) DO NOTHING", sql)
                            self.assertNotIn("infra_billing_records", sql)
                            self.assertIn("apply: sent 11 row(s)", out.getvalue())

    def test_main_custom_psql_and_explicit_database_id_and_period_30d(self):
        with mock.patch.dict(os.environ, base_env(), clear=False):
            with mock.patch.object(
                IMPORTER, "fetch_database_metadata", return_value=IMPORTER.DatabaseMetadata()
            ) as fetch_meta:
                with mock.patch.object(
                    IMPORTER, "fetch_database_stats", return_value=sample_stats()
                ) as fetch_stats:
                    with mock.patch.object(
                        IMPORTER, "utc_today", return_value=TODAY
                    ):
                        with mock.patch.object(IMPORTER, "apply_sql") as apply:
                            out = io.StringIO()
                            with contextlib.redirect_stdout(out):
                                code = IMPORTER.main(
                                    [
                                        "--database-id",
                                        "db-other_1",
                                        "--period",
                                        "30d",
                                        "--allow-30d-period",
                                        "--apply",
                                        "--psql-command",
                                        'psql -X "postgres://local/mathua"',
                                    ]
                                )
                    self.assertEqual(code, 0)
                    fetch_meta.assert_called_once_with(
                        database_id="db-other_1",
                        email=EMAIL,
                        api_key=API_KEY,
                        timeout=60.0,
                    )
                    fetch_stats.assert_called_once_with(
                        database_id="db-other_1",
                        period="30d",
                        email=EMAIL,
                        api_key=API_KEY,
                        timeout=60.0,
                    )
                    self.assertIn("mode=apply", out.getvalue())
                    self.assertIn("target=custom psql command", out.getvalue())
                    apply.assert_called_once()
                    command, sql, _timeout = apply.call_args.args
                    self.assertEqual(
                        command, ["psql", "-X", "postgres://local/mathua"]
                    )
                    self.assertIn("ON CONFLICT (record_hash) DO NOTHING", sql)

    def test_main_period_30d_without_flag_fails_before_network(self):
        with mock.patch.dict(os.environ, base_env(), clear=False):
            with mock.patch.object(IMPORTER, "fetch_database_metadata") as fetch_meta:
                err = io.StringIO()
                with contextlib.redirect_stderr(err):
                    code = IMPORTER.main(["--period", "30d"])
        self.assertEqual(code, 2)
        self.assertIn("--allow-30d-period", err.getvalue())
        fetch_meta.assert_not_called()

    def test_main_missing_credentials_and_database_id_do_not_fetch(self):
        with mock.patch.dict(
            os.environ, {"UPSTASH_DATABASE_ID": DATABASE_ID}, clear=True
        ):
            with mock.patch.object(IMPORTER, "fetch_database_metadata") as fetch_meta:
                err = io.StringIO()
                with contextlib.redirect_stderr(err):
                    code = IMPORTER.main([])
        self.assertEqual(code, 2)
        self.assertIn("UPSTASH_EMAIL", err.getvalue())
        fetch_meta.assert_not_called()

        with mock.patch.dict(
            os.environ,
            {"UPSTASH_EMAIL": EMAIL, "UPSTASH_API_KEY": API_KEY},
            clear=True,
        ):
            with mock.patch.object(IMPORTER, "fetch_database_metadata") as fetch_meta:
                err = io.StringIO()
                with contextlib.redirect_stderr(err):
                    code = IMPORTER.main([])
        self.assertEqual(code, 2)
        self.assertIn("UPSTASH_DATABASE_ID", err.getvalue())
        fetch_meta.assert_not_called()

    def test_main_missing_stats_fields_still_dry_runs(self):
        with mock.patch.dict(os.environ, base_env(), clear=False):
            with mock.patch.object(
                IMPORTER, "fetch_database_metadata", return_value=IMPORTER.DatabaseMetadata()
            ):
                with mock.patch.object(
                    IMPORTER, "fetch_database_stats", return_value={}
                ):
                    with mock.patch.object(
                        IMPORTER, "utc_today", return_value=TODAY
                    ):
                        out = io.StringIO()
                        with contextlib.redirect_stdout(out):
                            code = IMPORTER.main(["--apply"])
                        self.assertEqual(code, 0)
                        self.assertIn("rows=0 skipped=11", out.getvalue())
                        self.assertIn("apply: no rows to insert", out.getvalue())

    def test_main_apply_empty_rows_does_not_call_psql(self):
        with mock.patch.dict(os.environ, base_env(), clear=False):
            with mock.patch.object(
                IMPORTER, "fetch_database_metadata", return_value=IMPORTER.DatabaseMetadata()
            ):
                with mock.patch.object(IMPORTER, "fetch_database_stats", return_value={}):
                    with mock.patch.object(IMPORTER, "utc_today", return_value=TODAY):
                        with mock.patch.object(IMPORTER, "apply_sql") as apply:
                            out = io.StringIO()
                            with contextlib.redirect_stdout(out):
                                code = IMPORTER.main(["--apply"])
        self.assertEqual(code, 0)
        apply.assert_not_called()
        self.assertIn("apply: no rows to insert", out.getvalue())

    def test_main_runtime_error_redacts_all_credentials(self):
        with mock.patch.dict(os.environ, base_env(), clear=False):
            with mock.patch.object(
                IMPORTER,
                "fetch_database_metadata",
                side_effect=RuntimeError(
                    f"provider echoed {EMAIL} {API_KEY} Basic {AUTH_TOKEN}"
                ),
            ):
                err = io.StringIO()
                with contextlib.redirect_stderr(err):
                    code = IMPORTER.main([])
        self.assertEqual(code, 1)
        message = err.getvalue()
        self.assertIn("[REDACTED]", message)
        for secret in (EMAIL, API_KEY, AUTH_TOKEN):
            self.assertNotIn(secret, message)


if __name__ == "__main__":
    unittest.main()
