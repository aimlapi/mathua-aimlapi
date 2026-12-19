package storage

import (
	"context"
	"testing"
	"time"
)

func TestBillingTransactionsProviderNetAndDuplicatePayment(t *testing.T) {
	ctx := context.Background()
	repo := newTestStore(t)
	store := repo.(BillingRevenueStore)
	at := time.Date(2026, 12, 16, 17, 10, 52, 0, time.UTC)
	failed := BillingTransactionRecord{
		Provider: "paddle", ProviderTransactionID: "txn_dup", EventID: "evt_failed",
		Kind: "payment", Status: "failed", Currency: "USD",
		GrossMinor: 1150, FeeMinor: 108, NetMinor: 892, OccurredAt: at.Add(-time.Hour), Source: "test",
	}
	if inserted, err := store.RecordBillingTransaction(ctx, failed); err != nil || !inserted {
		t.Fatalf("record failed attempt: inserted=%v err=%v", inserted, err)
	}
	paid := BillingTransactionRecord{
		Provider: "paddle", ProviderTransactionID: "txn_dup", EventID: "evt_completed",
		Kind: "payment", Status: "completed", Currency: "USD",
		GrossMinor: 1150, FeeMinor: 108, NetMinor: 892, OccurredAt: at, Source: "test",
	}
	if inserted, err := store.RecordBillingTransaction(ctx, paid); err != nil || !inserted {
		t.Fatalf("record completed payment: inserted=%v err=%v", inserted, err)
	}
	duplicate := paid
	duplicate.EventID = "evt_paid_second_alias"
	if inserted, err := store.RecordBillingTransaction(ctx, duplicate); err != nil || inserted {
		t.Fatalf("duplicate provider transaction: inserted=%v err=%v", inserted, err)
	}
	totals, err := store.BillingTransactionTotals(ctx, at.Add(-2*time.Hour), at.Add(time.Hour))
	if err != nil || len(totals) != 1 {
		t.Fatalf("totals = %+v err=%v", totals, err)
	}
	// Net uses Paddle earnings (892), not gross - fee (1042 after tax).
	if totals[0].GrossMinor != 1150 || totals[0].FeeMinor != 108 || totals[0].NetMinor != 892 || totals[0].Payments != 1 {
		t.Fatalf("unexpected provider-net totals: %+v", totals[0])
	}
	daily, err := store.BillingTransactionDaily(ctx, at.Add(-2*time.Hour), at.Add(time.Hour))
	if err != nil || len(daily) != 1 {
		t.Fatalf("daily = %+v err=%v", daily, err)
	}
	if daily[0].GrossMinor != 1150 || daily[0].FeeMinor != 108 || daily[0].NetMinor != 892 || daily[0].Payments != 1 {
		t.Fatalf("unexpected provider-net daily: %+v", daily[0])
	}
}

func TestBillingReconciliationSQLiteAndPostgresParity(t *testing.T) {
	ctx := context.Background()
	repo := newTestStore(t)
	store, ok := repo.(BillingRevenueStore)
	if !ok {
		t.Fatalf("store %T lacks BillingRevenueStore", repo)
	}
	billingStore, ok := repo.(BillingStore)
	if !ok {
		t.Fatalf("store %T lacks BillingStore", repo)
	}
	at := time.Date(2026, 12, 18, 12, 0, 0, 0, time.UTC)
	from := at.Add(-24 * time.Hour)
	to := at.Add(24 * time.Hour)

	applyStatus := func(username, subID, status string, eventID string, when time.Time) {
		t.Helper()
		student, err := repo.CreateUser(username, username+"-"+time.Now().Format("150405.000000"), "hash")
		if err != nil {
			t.Fatalf("create user %s: %v", username, err)
		}
		sub := BillingSubscriptionRecord{
			StudentID: student.ID, Provider: "paddle", ProviderCustomerID: "ctm_" + subID,
			ProviderSubscriptionID: subID, PriceID: "pri_m", Status: status,
			CurrentPeriodEnd: at.Add(30 * 24 * time.Hour), LastEventAt: when, UpdatedAt: when,
		}
		event := BillingEventRecord{
			Provider: "paddle", EventID: eventID, EventType: "subscription.updated",
			StudentID: student.ID, ProviderSubscriptionID: subID, OccurredAt: when, ReceivedAt: when,
		}
		ent := EntitlementRecord{
			StudentID: student.ID, Plan: "premium", Status: "active", Source: "billing:paddle",
			ValidUntil: sub.CurrentPeriodEnd, UpdatedAt: when,
		}
		if _, outcome, err := billingStore.ApplyBillingEvent(sub, event, ent); err != nil || outcome != "applied" {
			t.Fatalf("apply %s: outcome=%q err=%v", subID, outcome, err)
		}
	}

	applyStatus("reconcile-paid", "sub_paid", "active", "evt_paid", at)
	applyStatus("reconcile-unpaid", "sub_active_unpaid", "active", "evt_unpaid", at.Add(time.Minute))
	applyStatus("reconcile-pastdue", "sub_pastdue_unpaid", "past_due", "evt_pastdue", at.Add(2*time.Minute))
	applyStatus("reconcile-trial", "sub_trialing_unpaid", "trialing", "evt_trial", at.Add(3*time.Minute))
	applyStatus("reconcile-failed", "sub_failed_unpaid", "active", "evt_failed_sub", at.Add(4*time.Minute))
	applyStatus("reconcile-settled", "sub_settled", "active", "evt_settled", at.Add(5*time.Minute))
	applyStatus("reconcile-canceled", "sub_canceled", "canceled", "evt_canceled", at.Add(6*time.Minute))
	// A stale event is stored with outcome stale and its older occurred_at.
	staleStudent, err := repo.CreateUser("reconcile-stale", "reconcile-stale-"+time.Now().Format("150405.000000"), "hash")
	if err != nil {
		t.Fatalf("create stale user: %v", err)
	}
	staleSub := BillingSubscriptionRecord{
		StudentID: staleStudent.ID, Provider: "paddle", ProviderCustomerID: "ctm_stale",
		ProviderSubscriptionID: "sub_stale", PriceID: "pri_m", Status: "canceled",
		CurrentPeriodEnd: at.Add(30 * 24 * time.Hour), LastEventAt: at.Add(7 * time.Minute), UpdatedAt: at.Add(7 * time.Minute),
	}
	staleEnt := EntitlementRecord{
		StudentID: staleStudent.ID, Plan: "premium", Status: "active", Source: "billing:paddle",
		ValidUntil: staleSub.CurrentPeriodEnd, UpdatedAt: at.Add(7 * time.Minute),
	}
	if _, outcome, err := billingStore.ApplyBillingEvent(staleSub, BillingEventRecord{
		Provider: "paddle", EventID: "evt_stale_base", EventType: "subscription.updated",
		StudentID: staleStudent.ID, ProviderSubscriptionID: "sub_stale",
		OccurredAt: at.Add(7 * time.Minute), ReceivedAt: at.Add(7 * time.Minute),
	}, staleEnt); err != nil || outcome != "applied" {
		t.Fatalf("stale base apply: outcome=%q err=%v", outcome, err)
	}
	staleEvent := BillingEventRecord{
		Provider: "paddle", EventID: "evt_stale", EventType: "subscription.updated",
		StudentID: staleStudent.ID, ProviderSubscriptionID: "sub_stale",
		OccurredAt: at.Add(-time.Hour), ReceivedAt: at.Add(8 * time.Minute),
	}
	if _, outcome, err := billingStore.ApplyBillingEvent(staleSub, staleEvent, staleEnt); err != nil || outcome != "stale" {
		t.Fatalf("stale apply: outcome=%q err=%v", outcome, err)
	}

	transactions := []BillingTransactionRecord{
		{
			Provider: "paddle", ProviderTransactionID: "txn_paid", EventID: "evt_txn_paid",
			ProviderSubscriptionID: "sub_paid", Kind: "payment", Status: "completed",
			Currency: "USD", GrossMinor: 1000, FeeMinor: 100, NetMinor: 900,
			OccurredAt: at.Add(10 * time.Minute), Source: "paddle_webhook",
		},
		{
			Provider: "paddle", ProviderTransactionID: "txn_settled", EventID: "evt_txn_settled",
			ProviderSubscriptionID: "sub_settled", Kind: "payment", Status: "completed",
			Currency: "USD", GrossMinor: 8400, FeeMinor: 470, NetMinor: 7930,
			OccurredAt: at.Add(11 * time.Minute), Source: "paddle_reconcile",
		},
		{
			Provider: "paddle", ProviderTransactionID: "txn_failed", EventID: "evt_txn_failed",
			ProviderSubscriptionID: "sub_failed_unpaid", Kind: "payment", Status: "failed",
			Currency: "USD", GrossMinor: 1000, FeeMinor: 0, NetMinor: 0,
			OccurredAt: at.Add(12 * time.Minute), Source: "paddle_webhook",
		},
		{
			Provider: "paddle", ProviderTransactionID: "adj_refund", EventID: "evt_adj_refund",
			Kind: "refund", Status: "approved", Currency: "USD",
			GrossMinor: 1000, FeeMinor: 0, NetMinor: 1000,
			OccurredAt: at.Add(-48 * time.Hour), Source: "paddle_webhook",
		},
	}
	for _, rec := range transactions {
		if _, err := store.RecordBillingTransaction(ctx, rec); err != nil {
			t.Fatalf("record %s: %v", rec.ProviderTransactionID, err)
		}
	}

	facts, err := store.BillingReconciliation(ctx, from, to)
	if err != nil {
		t.Fatalf("reconciliation: %v", err)
	}
	outcomes := map[string]int{}
	for _, row := range facts.EventsByOutcome {
		outcomes[row.Outcome] = row.Count
	}
	if outcomes["applied"] != 8 || outcomes["stale"] != 1 || len(outcomes) != 2 {
		t.Errorf("event outcomes = %+v, want applied=8 stale=1", facts.EventsByOutcome)
	}
	if facts.LastWebhookReceivedAt != at.Add(8*time.Minute).Format(time.RFC3339) {
		t.Errorf("last received_at = %q", facts.LastWebhookReceivedAt)
	}
	if facts.LastWebhookOccurredAt != at.Add(7*time.Minute).Format(time.RFC3339) {
		t.Errorf("last occurred_at = %q", facts.LastWebhookOccurredAt)
	}
	sources := map[string]int{}
	for _, row := range facts.TransactionsBySource {
		sources[row.Source] = row.Count
	}
	if sources["paddle_webhook"] != 2 || sources["paddle_reconcile"] != 1 || len(sources) != 2 {
		t.Errorf("transaction sources = %+v, want webhook=2 reconcile=1 (out-of-window excluded)", facts.TransactionsBySource)
	}
	kindStatus := map[string]int{}
	for _, row := range facts.TransactionsByKindStatus {
		kindStatus[row.Kind+"|"+row.Status] = row.Count
	}
	if kindStatus["payment|completed"] != 2 || kindStatus["payment|failed"] != 1 || len(kindStatus) != 2 {
		t.Errorf("kind/status counts = %+v", facts.TransactionsByKindStatus)
	}
	if facts.LastTransactionOccurredAt != at.Add(12*time.Minute).Format(time.RFC3339) {
		t.Errorf("last transaction occurred_at = %q", facts.LastTransactionOccurredAt)
	}
	gotSubs := map[string]BillingSubscriptionWithoutPayment{}
	for _, sub := range facts.SubscriptionsWithoutRecordedPayment {
		gotSubs[sub.ProviderSubscriptionID] = sub
	}
	wantMissing := []string{"sub_active_unpaid", "sub_failed_unpaid", "sub_pastdue_unpaid", "sub_trialing_unpaid"}
	if len(gotSubs) != len(wantMissing) {
		t.Errorf("subscriptions without payment = %+v, want %v", facts.SubscriptionsWithoutRecordedPayment, wantMissing)
	}
	for _, id := range wantMissing {
		sub, ok := gotSubs[id]
		if !ok {
			t.Errorf("missing subscription %s in %+v", id, facts.SubscriptionsWithoutRecordedPayment)
			continue
		}
		if sub.Provider != "paddle" || sub.PriceID != "pri_m" || sub.CurrentPeriodEnd.IsZero() {
			t.Errorf("safe metadata for %s = %+v", id, sub)
		}
	}
	if _, ok := gotSubs["sub_paid"]; ok {
		t.Errorf("paid subscription was listed as missing payment")
	}
	if _, ok := gotSubs["sub_settled"]; ok {
		t.Errorf("settled subscription was listed as missing payment")
	}
	if _, ok := gotSubs["sub_canceled"]; ok {
		t.Errorf("canceled subscription was listed as missing payment")
	}
}

func TestBillingTransactionsRecordListAndTotals(t *testing.T) {
	ctx := context.Background()
	repo := newTestStore(t)
	store, ok := repo.(BillingRevenueStore)
	if !ok {
		t.Fatalf("store %T lacks BillingRevenueStore", repo)
	}
	student, err := repo.CreateUser("Pay Learner", "pay-learner-"+time.Now().Format("150405.000000"), "hash")
	if err != nil {
		t.Fatalf("create user: %v", err)
	}
	at := time.Date(2026, 12, 18, 12, 0, 0, 0, time.UTC)
	payment := BillingTransactionRecord{
		Provider: "paddle", ProviderTransactionID: "txn_1", EventID: "evt_1",
		StudentID: student.ID, StudentUsername: "ignored", Kind: "payment", Status: "completed",
		Currency: "USD", GrossMinor: 1000, FeeMinor: 50, NetMinor: 950,
		OccurredAt: at, Source: "test",
	}
	if inserted, err := store.RecordBillingTransaction(ctx, payment); err != nil || !inserted {
		t.Fatalf("record payment: inserted=%v err=%v", inserted, err)
	}
	if inserted, err := store.RecordBillingTransaction(ctx, payment); err != nil || inserted {
		t.Fatalf("duplicate payment: inserted=%v err=%v", inserted, err)
	}
	refund := BillingTransactionRecord{
		Provider: "paddle", ProviderTransactionID: "adj_1", Kind: "refund", Status: "approved",
		StudentID: student.ID, Currency: "USD", GrossMinor: 200, OccurredAt: at.Add(time.Hour),
	}
	if _, err := store.RecordBillingTransaction(ctx, refund); err != nil {
		t.Fatalf("record refund: %v", err)
	}
	failed := BillingTransactionRecord{
		Provider: "paddle", ProviderTransactionID: "txn_fail", Kind: "payment", Status: "failed",
		StudentID: student.ID, Currency: "USD", GrossMinor: 1000, OccurredAt: at,
	}
	if _, err := store.RecordBillingTransaction(ctx, failed); err != nil {
		t.Fatalf("record failed payment: %v", err)
	}
	totals, err := store.BillingTransactionTotals(ctx, at.Add(-time.Hour), at.Add(2*time.Hour))
	if err != nil || len(totals) != 1 {
		t.Fatalf("totals = %+v err=%v", totals, err)
	}
	total := totals[0]
	if total.Currency != "USD" || total.GrossMinor != 1000 || total.RefundMinor != 200 ||
		total.FeeMinor != 50 || total.NetMinor != 750 || total.Payments != 1 || total.Refunds != 1 {
		t.Fatalf("unexpected totals: %+v", total)
	}
	daily, err := store.BillingTransactionDaily(ctx, at.Add(-time.Hour), at.Add(2*time.Hour))
	if err != nil || len(daily) != 1 {
		t.Fatalf("daily = %+v err=%v", daily, err)
	}
	if daily[0].Day != "2026-12-18" || daily[0].Currency != "USD" ||
		daily[0].GrossMinor != 1000 || daily[0].RefundMinor != 200 ||
		daily[0].FeeMinor != 50 || daily[0].NetMinor != 750 ||
		daily[0].Payments != 1 || daily[0].Refunds != 1 {
		t.Fatalf("unexpected daily point: %+v", daily[0])
	}
	recent, err := store.ListBillingTransactions(ctx, at.Add(-time.Hour), at.Add(2*time.Hour), 10)
	if err != nil || len(recent) != 3 {
		t.Fatalf("recent = %+v err=%v", recent, err)
	}
	foundUser := false
	for _, rec := range recent {
		if rec.StudentID == student.ID && rec.StudentName == "Pay Learner" && rec.StudentUsername != "" {
			foundUser = true
		}
	}
	if !foundUser {
		t.Errorf("recent transactions did not join the learner name: %+v", recent)
	}
}
