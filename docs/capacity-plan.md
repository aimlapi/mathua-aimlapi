# Capacity plan

> **Status note (2026-12-19):** This document records the Phase 0 baseline from 2026-10-25. It is not a current description of the application. The study answer path now requires `submission_id` and commits the submission, attempt, progress, topic speed, XP and effects in one transaction. Quiz and diagnostic sessions persist in Postgres/Neon and can resume on another replica. Production uses Neon Postgres and Upstash Redis. A standalone SymPy service (`mathua-sympy`) is deployed and wired into production and staging. Production has a 16-web-machine on-demand ceiling with minimum 1 running, one worker and a scale-to-zero SymPy machine reached over public HTTPS with bearer auth using `deploy/fly.scale.toml`.
>
> **Measured 100,000-user result (staging, 2026-12-18).** Staging ran in Fly `fra` with 16 web replicas (`performance-2x`, 4 GB), one worker (`shared-cpu-2x`, 2 GB), Neon staging compute fixed at 16 CU, `MATHUA_DB_MAX_OPEN=20`, `MATHUA_DB_MAX_IDLE=5`, batched anchor persistence (`MATHUA_BATCH_ANCHORS=1`) and local rate limiters (`MATHUA_LOADTEST=1`). A separate load generator in the same app created 100,000 guest users in 7.26 s and simulated each user answering one question every 20 s, with practice questions prefetched in batches of five as `LearnStepper` does. In 40 s it completed 199,897 answer submissions and 100,000 practice requests, all HTTP 200, for 4,981 answers/s. Answer latency was p50 9.45 ms, p95 144.7 ms and p99 227.4 ms; practice latency was p50 20.1 ms, p95 177.2 ms and p99 254.0 ms. A closed-loop 200-concurrent-client run that also called `/api/scores` every cycle reached 4,860 to 5,182 answers/s with zero errors and answer p50 about 16 ms and p95 about 47 ms in the run with full latency output.
>
> The measured configuration needs 16 web replicas and 16 Neon compute units. Production now has a 16-web-machine on-demand ceiling with minimum 1 running and Neon `0.25-8` CU max. The Launch plan rejects a `0.25` to `16` CU range because `max - min` is limited to 8 CU; 16 CU requires raising the minimum to 8 CU or changing the plan. The 100,000-user staging run had all 16 replicas and fixed 16 CU active rather than a cold simultaneous wake-up, so production does not claim the same capacity until an approved on-demand load test records that behavior and a production sizing and cost decision is approved. The answer path now makes two Postgres round trips per answer, one combined learner and effort read plus the single-statement commit; the scores endpoint makes one. Anchor persistence is coalesced in a 100 ms batch window. The measured staging run used local rate limiters. Production configuration enables the Redis-backed shared rate limiter from `REDIS_URL`. The v797 boot found the Upstash monthly request quota exhausted (`500000` used) and fell back to the bounded in-memory store because production and staging shared one Upstash database and both workers warmed three leaderboard keys every 25 seconds, about 622,000 commands per month before ordinary traffic. The worker now warms once at startup and fills the leaderboard cache on demand; load-test mode and `MATHUA_DISABLE_SHARED_REDIS=1` use memory only. The owner enabled Upstash Pay as You Go, production machines were restarted and connected to shared Redis, and staging was redeployed with load-test Redis disabled; command usage is now billed per command.

> **Usage-based infrastructure note (2026-12-19):** Resource metering, Free and Plus fair-use policies, admin cost reporting, provider billing import and deploy ceilings are implemented and deployed. Production uses the bounded defaults in `deploy/fly.scale.toml`: a 16-web-machine on-demand ceiling with autostop and minimum 1 running, 1 worker and a scale-to-zero SymPy machine. Neon production is `0.25` to `8` CU max; the Launch plan rejects a `0.25` to `16` CU range. The measured 100,000-user staging result used 16 web replicas and 16 Neon compute units all active, so production does not claim that capacity until an approved cold-start on-demand load test is recorded and a production sizing and cost decision is approved. The tenth run below records the clean cold-start transition. See `docs/usage-based-infrastructure.md`.
>
> **Cold-start on-demand tests (staging, 2026-12-20).** Ten on-demand runs used the approved temporary staging configuration: Fly `fra`, 16 web machines (`performance-2x`, 4 GB) with the cold config (`min_machines_running = 0`, `auto_stop_machines = stop`, public HTTP health), one `shared-cpu-2x` 2 GB worker, and Neon staging raised temporarily to `8-16` CU for the test and restored to `0.25-8` CU afterward. All web machines were stopped before the generator started, leaving only the worker running. The temporary Neon configuration needed no plan change and stayed far below the approved USD 75 one-time load-test cap; the rate-card estimate for all ten runs together is under USD 1, not a provider invoice.
>
> The first run (release v808, 01:29-01:33 UTC) created 99,982 of 100,000 guests (18 failures: 16 HTTP 500, 2 timeouts; first guest success 6.217 s), prefetched 99,981 practice batches, and then completed 90,688 of 199,962 answer submissions with 856.06 successes/s; all 109,274 failures were HTTP 409. Answer duration p50 was 615.98 ms, p95 1,798.89 ms and p99 2,802.05 ms, and target dispatch lag p50 was 33.07 s. Fly woke only three web replicas under that traffic (one worker plus three web started, 13 stopped).
>
> The second run (release v810, after anchor flush retry, 02:04-02:07 UTC) created 99,953 of 100,000 guests (47 HTTP 500; first guest success 5.974 s), prefetched all 99,953 practice batches, and completed 125,547 of 199,906 answer submissions with 1,428.53 successes/s. It still returned 74,342 HTTP 409 replies; every 409 body was `no server-side record of this question; re-serve it`, not a grading error. Wave 0 succeeded 53,261 times with 46,680 HTTP 409 replies; wave 1 succeeded 72,286 times with 27,662 HTTP 409 replies. Answer duration p50 was 465.88 ms, p95 1,376.34 ms and p99 3,015.15 ms, and target lag p50 was 24.99 s. Fly woke only four web replicas under that traffic (one worker plus four web started, 12 stopped). The persistence pressure came from anchor batching at 2,562 practice requests/s across those replicas: the flush transaction needed per-row round trips and fell behind, so answer requests arrived before the durable anchor was visible on another replica. The follow-up batched Postgres merge writes a 100-row chunk in a fixed number of statements.

The third run (release v811 with the batched Postgres anchor merge, 02:35-02:39 UTC) created 99,979 of 100,000 guests (21 HTTP 500; first guest success 6.052 s), prefetched all 99,979 practice batches at 2,583.61/s, and completed 199,836 of 199,958 answer submissions at 1,918.20 successes/s with zero HTTP 409 replies. The 122 answer failures were transport errors (102 deadline exceeded, 13 connection reset, 6 EOF, 1 transport); all HTTP responses were 200. Wave 0 succeeded 99,882 times with 97 transport failures; wave 1 succeeded 99,954 times with 25 transport failures. Answer duration p50 was 373.80 ms, p95 1,539.75 ms and p99 3,971.92 ms; learner throughput was 1,918.20 answers/s and total wall time was 220.84 s. Fly woke only three web replicas under that traffic (one worker plus three web started, 13 stopped), and the generator's dispatch lag was still large (p50 25.91 s) because it offered more concurrent work than those replicas completed.

The fourth run (release v816, 06:26-06:30 UTC) used higher concurrency to test whether Fly would wake more replicas: 1,000 guest creations, 1,500 practice prefetches and 5,000 concurrent answers. Fly woke nine web replicas (one worker plus nine web started, seven stopped). It created 100,000 of 100,000 guests, all HTTP 200 (first success 6.197 s, p50 310.74 ms, p95 1,033.66 ms, p99 6,348.84 ms). Practice prefetch succeeded 99,924 times with 76 deadline failures. Answers succeeded 54,957 times out of 199,848 requests: 139,443 returned HTTP 500 with body `failed to submit study answer` and 87 returned HTTP 409 with body `no server-side record of this question; re-serve it`; remaining failures were 1,682 deadline errors, 331 EOF errors, 31 connection resets and 3,317 transport errors. Answer latency was p50 1,451.8 ms, p95 11,783.83 ms and p99 29,777.69 ms; target dispatch lag p50 was 45.64 s. Wave 0 had 54,957 successes, 40,652 HTTP 500s and 44 HTTP 409s. Wave 1 had zero successes, 98,791 HTTP 500s and 43 HTTP 409s. This run was not a capacity success: the higher concurrency woke more replicas, but the staging branch reached the shared project storage limit during the answer waves.

The fifth run (07:02-07:03 UTC) attempted the same cold start after the fourth run and aborted during guest creation with 100,000 HTTP 500 responses `failed to create guest`. Logs on several web replicas reported `metering: usage: daily upsert: ERROR: could not extend file because project size limit (3072 MB) has been exceeded (SQLSTATE 53100)`. Staging had accumulated 3,049 MB of load-test data across the first four runs, and the Neon project storage limit of 3,072 MB applies to the whole project shared by the production and staging branches. Production branch `br-divine-sky-bhhi2urc` held 1,531 MB and was not modified; production logs showed no matching storage errors and production health stayed 200. This matches the fourth run's transition from successful answer commits to HTTP 500 failures: after 54,957 successful answer submissions, writes could no longer extend the project's storage. The fourth run did not log the underlying answer-path error because the application returned the generic message until the new logging line was deployed.

The staging branch was cleaned before another run. Only staging branch `br-spring-firefly-bhyr4emi` was truncated, leaving production data untouched. Staging dropped from 3,049 MB with 410,181 students, 492,219 attempts and 492,219 answer submissions to 13 MB with zero user rows. The worker was restored and both staging processes were verified healthy.

The sixth run (staging debug image from v816 adding study-answer error logging, 07:08-07:13 UTC) ran on the cleaned staging branch with the same 1,000/1,500/5,000 concurrency. Fly woke six web replicas (one worker plus six web started, ten stopped). It created 99,921 of 100,000 guests with 79 HTTP 500s `failed to create guest` and first success at 6.831 s. Practice prefetch succeeded 99,500 times with 421 deadline failures. Answers succeeded 183,568 times out of 199,000 requests; all HTTP responses were 200, with zero answer HTTP 500s and zero HTTP 409s. The 15,432 failures were transport errors: 2,419 deadline errors, 444 EOF errors, 62 connection resets and 12,507 transport errors. Answer latency was p50 1,717.67 ms, p95 6,352.96 ms and p99 30,000.37 ms; target dispatch lag p50 was 42.87 s, p95 65.50 s and p99 75.64 s. Wave 0 had 86,339 successes and 13,161 failures; wave 1 had 97,229 successes and 2,271 failures. The study-answer server error log was empty, consistent with removing the project storage limit and eliminating the answer HTTP 500 storm. The only captured error was a worker startup log during machine transition reporting `the database system is shutting down (SQLSTATE 08P01)`, not an answer-path failure.

The seventh run (release v819, 08:54-08:57 UTC) ran the same 16-web cold configuration with Neon temporarily at `8-16` CU and a two-wave HTTP/2 generator in open-loop mode. All 100,000 guest creations and 100,000 practice prefetches returned HTTP 200, but only 76,096 of 200,000 answers succeeded (908.69 answers/s). Answers returned 76 HTTP 500s, 1,862 HTTP 503s and 76,096 HTTP 200s; the remaining failures included 74,351 client timeout details and 30,382 `cannot assign requested address` details as the generator exhausted its 28,232 local ephemeral ports. Answer duration was p50 26,882.28 ms, p95 37,682.66 ms and p99 41,447.62 ms, and target dispatch lag was p50 35.31 s, p95 55.90 s and p99 60.97 s. Only six web replicas woke. Captured server logs showed 28 `SQLSTATE 40P01` deadlocks, 36 `SQLSTATE 57P01` administrator terminations and 11 `SQLSTATE 08P01` shutdowns while Neon operations started at 08:54:19 completed only at 08:55:31 during the load (08:54:20-08:56:34). This run exposed a compute-transition overlap, repeated startup migration DDL and local generator port exhaustion rather than described capacity.

PostgreSQL startup migrations were fixed before the next run. Every process previously executed the baseline schema and additive `ALTER TABLE` statements on startup, which acquired table locks whenever a replica woke. `Migrate()` now acquires a PostgreSQL session advisory lock, records schema baseline version 0 in `schema_migrations` and runs the baseline DDL once per database; the versioned data migrations still use their existing markers, index helpers skip existing indexes, and tests cover baseline restoration plus concurrent replica startup. Release v820 (2026-12-20T09:31:47Z, image `registry.fly.io/mathua:deployment-01MA9CHR9EQKX7JVM8EK4C89EN`) deployed the change.

The eighth run (release v820, 09:36-09:40 UTC) waited for all Neon compute operations started by the setup patch to finish before loading and ran a closed-loop HTTP/2 generator with 15,000 concurrent answers and two waves. All 100,000 guest creations and 100,000 practice prefetches returned HTTP 200. Answers succeeded 159,932 times out of 200,000: responses were 159,932 HTTP 200 and 5,073 HTTP 503 `server busy, retry shortly`, with zero HTTP 500 and zero HTTP 409 responses. The remaining 34,995 requests ended without an HTTP response because of EOFs (9,829), deadline errors, 20,980 local `cannot assign requested address` failures, TLS handshake timeouts (645), request cancellations and connection resets. Answer duration was p50 2,987.81 ms, p95 14,797.2 ms and p99 30,010.93 ms; target dispatch lag was p50 18.56 s, p95 31.16 s and p99 38.64 s; throughput was 1,708.61 answers/s. Server error logs were empty. Only six web replicas woke, gradually over two minutes. Transport counters recorded 365,005 HTTP/2 responses, zero HTTP/1 responses, 115,999 TCP dial attempts and 53,178 dial failures, so the generator's connection churn and local port exhaustion still prevent a capacity result.

> The ninth run (release v820, 09:54-10:04 UTC) retried with the corrected HTTP/1.1 transport and five waves of 15,000 concurrent answer workers. It created 99,995 of 100,000 guests (5 client timeouts) and prefetched 99,872 practice batches (123 deadline and timeout failures). Answers succeeded 382,552 times out of 499,360 requests at 1,454.68 successes/s: 382,552 returned HTTP 200 and 20,825 returned HTTP 503 `server busy, retry shortly`, with zero HTTP 500 and zero HTTP 409 responses. The remaining 95,983 answer failures produced no HTTP response, including 76,146 transport errors (76,140 local `cannot assign requested address`), 15,566 deadline errors, 4,218 EOFs and 53 connection resets. Answer duration was p50 3,378.27 ms, p95 16,674.4 ms and p99 30,254.03 ms; target dispatch lag was p50 82.40 s, p95 143.995 s and p99 148.972 s. HTTP/1.1 connections woke more replicas than HTTP/2: up to 14 web machines were started or starting together, and cleanup returned staging to two machines. The single live worker log at 09:56:44, before the generator started, reported `terminating connection due to administrator command (SQLSTATE 57P01)`; answer server error logs were empty. Transport counters recorded 603,272 HTTP/1.1 responses, zero HTTP/2 responses, 350,974 TCP dial attempts and 238,768 dial failures, with 331,986 of those dial attempts in the answer phase and 238,746 failures, so saturation and client timeouts still exhausted the generator's 28,232 local ephemeral ports. This run is not a capacity success.

A forced HTTP/1.1 transport attempt failed before creating any guests because the cloned transport still advertised HTTP/2 in TLS ALPN, so the server sent HTTP/2 frames to Go's HTTP/1.1 parser (`malformed HTTP response` on 97,198 requests). The transport was corrected to offer only `http/1.1` in ALPN, and the ninth run used it.

The first nine runs are cold-start measurements, not a 100,000-user production capacity claim. Fly woke between 3 and 14 of 16 replicas on demand. The sixth run still had 79 guest creation HTTP 500s, 421 practice deadline failures, 15,432 answer transport failures and 42.87 s p50 dispatch lag; the seventh run had 76 HTTP 500s, 1,862 HTTP 503s, 123,904 failures, only 76,096 successful answers and six replicas waking; the eighth run had zero answer HTTP 500s and zero HTTP 409s with 159,932 of 200,000 answers succeeding, but 5,073 HTTP 503s, 34,995 failures without a response and six replicas awake; the ninth run woke up to 14 replicas with HTTP/1.1 but still had 20,825 HTTP 503s, 76,146 transport errors and only 382,552 of 499,360 answers succeeding. The fourth and fifth runs identified a shared Neon project storage limit as a capacity risk: staging load-test data must be cleaned between runs so the project's 3,072 MB limit does not block writes for either branch. PostgreSQL startup migrations now serialize schema baseline DDL once per database under an advisory lock and version 0 marker instead of running on every replica boot. On an already migrated database, startup checks the baseline and all versioned data markers before entering the migration lock path, so normal replicas never touch the lock. Pending migrations hold a transaction-scoped advisory lock, which is released on commit or rollback and cannot leak through the transaction pooler. The approved staging spend cap was USD 75 one-time; these tests made no Neon plan change and used temporary `8-16` CU for minutes, for a rate-card estimate under USD 1 across the first nine runs (not a provider invoice). Staging was restored to normal configuration with two machines and `/api/health` HTTP 200, and Neon staging was restored to `0.25-8` CU after each run.

> **Clean cold-start run (staging, 2026-12-20, 16:00-16:02 UTC).** The tenth run used the same 16-web cold configuration and Neon staging at `8-16` CU, with all 16 web machines stopped before load. The harness used a bounded HTTP/2 pool with `-connections 256`, 950 concurrent requests and per-request timeout 60 s. All 400,000 responses completed over 290 TCP dial attempts with zero dial failures and zero HTTP/1.1 fallbacks, removing local ephemeral-port exhaustion. All 16 web replicas started. Guest creation succeeded 100,000 of 100,000 (first success 14.58 s, p50 190.41 ms, p95 286.08 ms, p99 2,933.66 ms; 43.40 s at 2,304.12/s). Practice prefetch succeeded 100,000 of 100,000 (p50 207.88 ms, p95 436.16 ms, p99 636.44 ms; 25.43 s at 3,932.69/s). Answers succeeded 200,000 of 200,000 with HTTP 200: wave 0 succeeded 100,000 of 100,000 and wave 1 succeeded 100,000 of 100,000, with zero HTTP 500, 409, 503 or transport failures. Answer latency was p50 279.49 ms, p95 524.28 ms and p99 681.74 ms; total throughput was 3,074.31 answers/s over 65.06 s. Target dispatch lag was p50 14.27 s, p95 23.96 s and p99 24.77 s because the 950-worker cap bounded offered concurrency. This closes the clean controlled cold-transition gate: all 16 replicas started without local port exhaustion or request errors. It is not the higher-throughput warm baseline; production still needs an owner-approved sizing and monthly cost decision before claiming 100,000-user capacity. Staging was restored to one web machine, one worker, normal configuration, a 13 MB empty database and Neon staging `0.25-8` CU afterward. The run stayed far below the approved USD 75 one-time staging cap; this is a rate-card estimate, not a provider invoice.

> **Production-range comparison (staging, 2026-12-20, 16:08-16:12 UTC).** An eleventh cold run repeated the same bounded HTTP/2 pool and 950 concurrent requests with Neon staging at the current production range `0.25-8` CU. All 16 web replicas started, guest creation and practice prefetch each succeeded 100,000 of 100,000, and all 400,000 responses completed over 289 TCP dial attempts with zero dial failures. Answers succeeded 199,950 of 200,000 with HTTP 200 and 50 returned HTTP 409 `no server-side record of this question; re-serve it` (wave 0: 99,950 of 100,000; wave 1: 100,000 of 100,000). Answer throughput was 1,798.75/s over 111.16 s with p50 378.09 ms, p95 1,446.07 ms and p99 2,444.5 ms; target dispatch lag was p50 50.13 s and p99 70.63 s. Guest creation took 63.48 s and practice prefetch 54.44 s. Current production Neon range therefore handled the cohort but did not meet the zero-error 8-16 CU result. Staging was restored to one web machine, one worker, a 13 MB empty database and Neon `0.25-8` CU.

> **Production sizing recommendation (awaiting owner approval).** Keep the 16-web-machine on-demand Fly ceiling, one worker and scale-to-zero SymPy. For the measured zero-error 100,000-user configuration, promote production Neon from `0.25-8` to `8-16` CU. At the configured list-price rate card this raises the minimum Neon estimate from about USD 22 to USD 701 per month (about USD 679 more). A one-web, worker, SymPy and 8 CU minimum floor is about USD 846 per month; running all 16 web machines and 16 CU continuously would be about USD 2,536 per month before storage, AI and egress. Staying at `0.25-8` keeps the floor near USD 167 and the full continuous ceiling near USD 1,836 per month, but the measured eleventh run had 50 recoverable 409 replies and lower throughput. These are rate-card estimates, not provider invoices; no production resource or plan change has been made. A guarded temporary auto-raise controller can switch production from `0.25-8` to `8-16` CU only during sustained database-capacity pressure with a hard 20 minute maximum, 10 minute cooldown and 1 hour monthly raised-time budget, avoiding the continuous 8 CU minimum. The trigger counts only database-backed learning API load shedding while successful database query p95 latency exceeds the configured threshold. The controller runs only in the worker, verifies the actual endpoint range with GET, persists budget accrual and lease state durably and exposes read-only status at `GET /api/admin/infrastructure/neon-autoraise`.

Status: Phase 0, measurement only. This document does not authorize a storage
migration, Redis or multiple API replicas.

## 1. Target and assumptions

The planning target is 50,000 concurrent learners. Concurrency alone does not
give an answer rate. The answer rate is:

```
answers/second = concurrent learners / seconds between answers
```

At one answer every 20 seconds, 50,000 concurrent learners produce 2,500
answers per second. At one answer every 30 seconds they produce about 1,667
answers per second. A learner who is reading a lesson, reviewing a profile or
waiting between questions answers more slowly.

The Phase 0 measurements below are expressed in scenario requests per second and
in answer submissions per second. They must not be read as proof that 50,000
concurrent learners are supported.

The earlier estimate of 5,000 to 12,000 writes per second is not a measured
requirement and is not a Phase 0 gate. Phase 0 counts actual writes per answer
and reports them instead of treating the estimate as fact.

## 2. Phase 0 scope

Phase 0 answers four questions.

1. Can the current APIs be driven by a reproducible load test?
2. Where do latency and errors actually appear?
3. Is the current answer write path safe under retries and concurrent
   submissions?
4. Does Postgres remove a measured bottleneck or only move it?

Phase 0 does not change the production architecture. It does not migrate
SQLite, add Redis or add replicas. Those changes need evidence from this phase.

## 3. Audit findings

### 3.1 Study answer path

`POST /api/study/answer` calls `Engine.SubmitStudyAnswer`, which performs three
separate operations:

1. `applyGradedAttempt` updates progress, mastery evidence, SM-2, weakness and
   other learner state.
2. `RecordAttempt` inserts an attempts row.
3. `AwardXP` inserts an XP event keyed by `attempt:<attemptID>`.

The attempt ID is built from student, concept and the current nanosecond. Every
request creates a new ID. The client sends `retryAttempts: 1` and its comment
claims the engine replays an existing attempt ID. It does not. An exact retry is
therefore graded again and writes a second attempt and a second XP event.

`AwardXP` is idempotent only when the caller supplies the same event key. The
database has the right unique constraint. The caller does not supply a stable
key.

No transaction spans progress, attempt and XP. A crash between calls can leave
progress updated without an attempt, or an attempt without its XP event.

### 3.2 Durability rule

An accepted answer must be durably recorded before the API returns XP and a
verdict. The durable record is the attempts row plus the learner state changed
by that answer.

XP, progress and the attempt row must commit together. Alternatively the
attempt and an outbox record must commit together and a worker must finish the
remaining effects. A cache may hold the live session, but it must never be the
only record of an accepted answer, an XP award or a mastery change.

The synchronous set is the attempt row, the XP event, the progress and mastery
change and the idempotency key. These affect the next recommendation and the
learner's visible XP, so they cannot be eventually consistent. Activity feed
entries, leaderboard aggregates, analytics and notification email may be
asynchronous.

Every answer request must carry a stable idempotency key. A retry with the same
key returns the original result and writes nothing new. The current study path
does not satisfy this rule.

### 3.3 Idempotency retention

An idempotency key may be compacted only after its response is no longer needed.
It must never be deleted while the attempt and XP rows it guards still exist,
because deleting the key reopens the duplicate-award window.

The safe policy is:

- keep the full response for at least the client retry window, currently seven days
- after that, keep the key, request hash and attempt id as a tombstone
- do not delete tombstones while the guarded attempt exists
- if a tombstone is later pruned, prune it only together with the attempt and XP
  rows it guards, never on its own

A request that arrives after compaction receives an explicit expired-submission
response instead of being graded again.

Implemented 2026-12-19 in `internal/storage/submissions.go`. The hourly worker
calls `CompactStudySubmissions` with a seven-day cutoff in bounded batches of
5000. Compaction replaces `response_json` with `{"expired":true}` while keeping
the submission key, request hash and attempt id. A replay with the matching
request hash returns `ErrStudySubmissionExpired`; a mismatched payload still
returns `ErrStudySubmissionPayloadMismatch`, because mismatch is checked first.
Tombstones are not deleted by this job.

### 3.4 Database behaviour

SQLite runs with WAL, foreign keys, a five second busy timeout and eight open
connections. Postgres uses twenty-five open connections and five idle
connections. Postgres supports the same repository interface.

The answer path is not one transaction. Several storage methods commit
separately. Postgres removes SQLite's single-writer limitation but does not by
itself make the application write path atomic.

### 3.5 Shared state

Live quiz sessions, diagnostic sessions and rate limiters are held in process
memory. A second API replica cannot resume a session created by another replica.
A restart loses live sessions. This is a scaling blocker, but Phase 0 measured
the current single-process path first.

### 3.6 Grading

Most grading is Go. Symbolic grading can call SymPy after an exact-match fast
path. The local probe needed a deliberately equivalent expression to exercise
SymPy. Submitting the exact expected string does not.

## 4. Load-test scenario

`loadtest/barrage-study-loop.yaml` now drives the current APIs:

- create a guest
- fetch `GET /api/lessons/arith.add.single/practice`
- submit one `POST /api/study/answer`
- read `GET /api/scores/{student}`
- read the graph and leaderboard in a separate browse scenario

The guest is created inside each journey because Barrage has no setup phase.
The result is a new-learner journey, not a returning learner answering twenty
questions. The SQLite database runner adds the read shapes used by profile,
history and recommendation pages.

The symbolic probe uses `alg.poly.division`, submits an equivalent expression
such as `(answer)` and therefore exercises SymPy instead of the exact-match fast
path.

## 5. Phase 0 gates

Phase 0 passes only when all of these are true.

| Gate | Result |
|---|---|
| Reproducible scenario against current APIs | Pass |
| Measured p50, p95 and p99 with error rates | Pass |
| Database read work separated from answer writes | Pass |
| Grading path measured with SymPy actually invoked | Pass |
| Retry or concurrent duplicate cannot duplicate XP | Fail |
| No lost attempt between progress, attempt and XP | Fail, no shared transaction |
| Postgres transaction and pool audit complete | Partial |
| Baseline report states pass or fail explicitly | Pass, this document and `capacity-baseline.md` |

The retry and durability failures are not acceptable for 50,000 concurrent
learners. They are also present at the current traffic level.

## 6. What the measurements justify

The measurements justify:

- profiling the answer path before any infrastructure change
- adding a stable attempt or idempotency key
- making progress, attempt and XP one atomic operation
- auditing the Postgres write path with concurrent submissions
- keeping the current single-process architecture for now

The measurements do not yet justify:

- Redis
- multiple API replicas
- a SQLite to Postgres migration for throughput alone
- a larger machine as the primary fix

Postgres may still be required for availability and backup recovery. That is a
reliability decision, not a throughput conclusion from this phase.

## 7. Next phase conditions

Phase 1 starts only after Phase 0 fixes or explicitly accepts the retry and
durability gaps.

The first engineering work is:

1. Add a stable idempotency key to the study answer request.
2. Make the attempt write and XP award idempotent under the same key.
3. Audit the Postgres transaction boundaries for progress, attempt and XP.
4. Profile the in-process answer path and confirm which lock or CPU work causes
   the collapse between concurrency 40 and 80.
5. Repeat the baseline against a production-sized database.

Only then should the plan decide between a larger machine, Postgres, Redis or
replicas.
