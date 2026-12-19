package main

import "testing"

func TestSharedRedisIsDisabledForLoadTestAndExplicitOptOut(t *testing.T) {
	t.Setenv("REDIS_URL", "rediss://example.invalid:6379")
	t.Setenv("MATHUA_LOADTEST", "")
	t.Setenv("MATHUA_DISABLE_SHARED_REDIS", "")
	if got := sharedRedisURL(); got != "rediss://example.invalid:6379" {
		t.Fatalf("ordinary env: sharedRedisURL = %q", got)
	}
	t.Setenv("MATHUA_LOADTEST", "1")
	if got := sharedRedisURL(); got != "" {
		t.Fatalf("load-test env used shared Redis URL %q", got)
	}
	t.Setenv("MATHUA_LOADTEST", "")
	t.Setenv("MATHUA_DISABLE_SHARED_REDIS", "true")
	if got := sharedRedisURL(); got != "" {
		t.Fatalf("disabled env used shared Redis URL %q", got)
	}
}
