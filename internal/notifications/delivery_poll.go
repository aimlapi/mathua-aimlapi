package notifications

import "time"

const (
	// deliveryPollBusy is the wait after a pass that claimed due deliveries.
	// The previous fixed ticker waited 30 seconds between passes, so this
	// drains a backlog faster while rows remain due.
	deliveryPollBusy = 5 * time.Second
	// deliveryPollIdleMax bounds the wait when no delivery row is due. The
	// previous loop queried the claim statement every 30 seconds forever;
	// backing off to 60 seconds halves that idle load while keeping a newly
	// due notification visible to the delivery loop within a minute.
	deliveryPollIdleMax = 60 * time.Second
)

// DeliveryPoller spaces notification delivery passes. It is a pure state
// machine with no clock or goroutine so the backoff policy can be tested
// without a worker or a database.
type DeliveryPoller struct {
	wait time.Duration
}

// NewDeliveryPoller starts at the busy interval, so the first idle pass backs
// off from the same floor as a pass that found work.
func NewDeliveryPoller() *DeliveryPoller {
	return &DeliveryPoller{wait: deliveryPollBusy}
}

// Next records one delivery pass and returns how long to wait before the next
// pass. A successful pass that claimed at least one due row resets the wait to
// deliveryPollBusy. An empty pass, or any error, doubles the wait up to
// deliveryPollIdleMax. Errors count as idle so a failing store or provider
// cannot make the worker retry in a tight loop.
func (p *DeliveryPoller) Next(result DeliveryResult, err error) time.Duration {
	if p.wait < deliveryPollBusy || p.wait > deliveryPollIdleMax {
		p.wait = deliveryPollBusy
	}
	if err == nil && result.Claimed > 0 {
		p.wait = deliveryPollBusy
		return p.wait
	}
	wait := p.wait
	p.wait *= 2
	if p.wait > deliveryPollIdleMax {
		p.wait = deliveryPollIdleMax
	}
	return wait
}
