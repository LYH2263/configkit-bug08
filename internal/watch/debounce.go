package watch

import "time"

// Debounce returns a channel that fires after quiet period.
func Debounce(interval time.Duration) (<-chan struct{}, func()) {
	ch := make(chan struct{}, 1)
	var timer *time.Timer
	stop := func() {
		if timer != nil {
			timer.Stop()
		}
	}
	reset := func() {
		if timer != nil {
			timer.Stop()
		}
		timer = time.AfterFunc(interval, func() {
			select {
			case ch <- struct{}{}:
			default:
			}
		})
	}
	reset()
	return ch, stop
}
