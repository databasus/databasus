package catalog

// CopyDeliveryWake tells the copy worker that a commit planned copies, so they start without waiting
// for its next pass. A wake that arrives while one is already waiting adds nothing, because the
// worker's pass takes every due copy.
type CopyDeliveryWake struct {
	signal chan struct{}
}

func NewCopyDeliveryWake() *CopyDeliveryWake {
	return &CopyDeliveryWake{signal: make(chan struct{}, 1)}
}

// Wake is called after the commit, so the worker sees the planned copies.
func (w *CopyDeliveryWake) Wake() {
	select {
	case w.signal <- struct{}{}:
	default:
	}
}

func (w *CopyDeliveryWake) GetSignal() <-chan struct{} {
	return w.signal
}
