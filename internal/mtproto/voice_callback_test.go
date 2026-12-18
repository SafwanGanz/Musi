//go:build linux && cgo

package mtproto

import "testing"

func TestConnectionChangeNotifiesWaiter(t *testing.T) {
	const chatID int64 = 12345
	events := make(chan int, 1)
	connectionWaiters.Store(chatID, events)
	t.Cleanup(func() {
		connectionWaiters.Delete(chatID)
	})

	notifyNativeConnectionChange(chatID, ntgConnectionConnected)
	select {
	case state := <-events:
		if state != ntgConnectionConnected {
			t.Fatalf("got state %d, want connected (%d)", state, ntgConnectionConnected)
		}
	default:
		t.Fatal("connection state was not delivered to its waiter")
	}
}
