package storage

import (
	"fmt"
	"testing"
)

// These vectors are also asserted by scripts/test_import_neon_usage.py and
// scripts/test_import_upstash_usage.py. Keep them in sync so the operator
// importers and storage.hashInfraRecord compute the same record hash.
func TestHashInfraRecordImporterVectors(t *testing.T) {
	cases := []struct {
		name string
		part []string
		want string
	}{
		{
			name: "compute cu seconds",
			part: []string{
				"neon", "postgres", "compute_cu_seconds",
				"2026-12-14", "2026-12-15", "cu_seconds",
				"neon_consumption_history_v2", fmt.Sprintf("%.6f", 84.0),
			},
			want: "c29f3478126e9b07b89a5bdb0eac6f85",
		},
		{
			name: "public transfer bytes",
			part: []string{
				"neon", "postgres", "public_network_transfer_bytes",
				"2026-12-14", "2026-12-15", "bytes",
				"neon_consumption_history_v2", fmt.Sprintf("%.6f", 1414.0),
			},
			want: "1778a85861ad1bfcd8b241f9895dbcdc",
		},
		{
			name: "fractional compute value",
			part: []string{
				"neon", "postgres", "compute_cu_seconds",
				"2026-12-15", "2026-12-16", "cu_seconds",
				"neon_consumption_history_v2", fmt.Sprintf("%.6f", 123.5),
			},
			want: "3a1e1a8acc45ed026631ce4aca96db23",
		},
		{
			name: "upstash daily net commands",
			part: []string{
				"upstash", "redis", "daily_net_commands",
				"2026-12-19", "2026-12-19", "commands",
				"upstash_developer_api", fmt.Sprintf("%.6f", 12345.0),
			},
			want: "8096dbf2475114fad3bce00d900016b8",
		},
		{
			name: "upstash daily bandwidth bytes",
			part: []string{
				"upstash", "redis", "daily_bandwidth_bytes",
				"2026-12-19", "2026-12-19", "bytes",
				"upstash_developer_api", fmt.Sprintf("%.6f", 50444740913.0),
			},
			want: "1a681f25fcb7eecea9ae43603b0ec6ad",
		},
		{
			name: "upstash month to date requests",
			part: []string{
				"upstash", "redis", "month_to_date_requests",
				"2026-12-01", "2026-12-19", "requests",
				"upstash_developer_api", fmt.Sprintf("%.6f", 500000.0),
			},
			want: "d83925a21613f02858fa3e8d98d3a79f",
		},
		{
			name: "upstash month to date billing",
			part: []string{
				"upstash", "redis", "month_to_date_billing_usd",
				"2026-12-01", "2026-12-19", "USD",
				"upstash_developer_api", fmt.Sprintf("%.6f", 12.5),
			},
			want: "96e7543e5c2643335de7d1f538850de2",
		},
		{
			name: "upstash current storage bytes",
			part: []string{
				"upstash", "redis", "current_storage_bytes",
				"2026-12-19", "2026-12-19", "bytes",
				"upstash_developer_api", fmt.Sprintf("%.6f", 2048.0),
			},
			want: "3f41ed9830fc14f59e952e085d485338",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := hashInfraRecord(tc.part...); got != tc.want {
				t.Fatalf("hashInfraRecord = %q, want %q", got, tc.want)
			}
		})
	}
}
