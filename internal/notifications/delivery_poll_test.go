package notifications

import (
	"errors"
	"testing"
	"time"
)

func TestDeliveryPollerStaysBusyWhileRowsAreClaimed(t *testing.T) {
	poller := NewDeliveryPoller()
	for i, result := range []DeliveryResult{
		{Claimed: 1, Sent: 1},
		{Claimed: 20, Sent: 20},
		{Claimed: 1, Suppressed: 1},
		{Claimed: 1, Retried: 1},
	} {
		if got := poller.Next(result, nil); got != deliveryPollBusy {
			t.Fatalf("pass %d wait = %s, want %s for %+v", i, got, deliveryPollBusy, result)
		}
	}
}

func TestDeliveryPollerBacksOffIdleToCap(t *testing.T) {
	poller := NewDeliveryPoller()
	want := []time.Duration{
		5 * time.Second,
		10 * time.Second,
		20 * time.Second,
		40 * time.Second,
		60 * time.Second,
		60 * time.Second,
		60 * time.Second,
	}
	for i, expected := range want {
		if got := poller.Next(DeliveryResult{}, nil); got != expected {
			t.Fatalf("idle pass %d wait = %s, want %s", i, got, expected)
		}
	}
}

func TestDeliveryPollerResetsAfterIdleStreak(t *testing.T) {
	poller := NewDeliveryPoller()
	for _, expected := range []time.Duration{5 * time.Second, 10 * time.Second, 20 * time.Second} {
		if got := poller.Next(DeliveryResult{}, nil); got != expected {
			t.Fatalf("idle wait = %s, want %s", got, expected)
		}
	}
	if got := poller.Next(DeliveryResult{Claimed: 1}, nil); got != deliveryPollBusy {
		t.Fatalf("wait after work = %s, want %s", got, deliveryPollBusy)
	}
	if got := poller.Next(DeliveryResult{}, nil); got != deliveryPollBusy {
		t.Fatalf("first idle wait after reset = %s, want %s", got, deliveryPollBusy)
	}
	if got := poller.Next(DeliveryResult{}, nil); got != 2*deliveryPollBusy {
		t.Fatalf("second idle wait after reset = %s, want %s", got, 2*deliveryPollBusy)
	}
}

func TestDeliveryPollerTreatsErrorAsIdle(t *testing.T) {
	poller := NewDeliveryPoller()
	if got := poller.Next(DeliveryResult{Claimed: 5, Sent: 5}, errors.New("store unavailable")); got != deliveryPollBusy {
		t.Fatalf("first failed pass wait = %s, want %s", got, deliveryPollBusy)
	}
	if got := poller.Next(DeliveryResult{}, errors.New("store unavailable")); got != 2*deliveryPollBusy {
		t.Fatalf("second failed pass wait = %s, want %s", got, 2*deliveryPollBusy)
	}
}

func TestDeliveryPollerZeroValueIsUsable(t *testing.T) {
	var poller DeliveryPoller
	if got := poller.Next(DeliveryResult{}, nil); got != deliveryPollBusy {
		t.Fatalf("zero value wait = %s, want %s", got, deliveryPollBusy)
	}
}
