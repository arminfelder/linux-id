package fidohid

import "testing"

func isClosed(ch <-chan struct{}) bool {
	select {
	case <-ch:
		return true
	default:
		return false
	}
}

func TestCancel_OnlySameChannel(t *testing.T) {
	var r cancelableRequest
	canceled := r.start(1)

	r.cancel(2)
	if isClosed(canceled) {
		t.Fatal("a different channel canceled the request")
	}
	r.cancel(1)
	if !isClosed(canceled) {
		t.Fatal("the request was not canceled")
	}
}

func TestCancel_RepeatedDoesNotAffectNextRequest(t *testing.T) {
	var r cancelableRequest
	r.cancel(1) // no request yet
	r.start(1)
	r.cancel(1)
	r.cancel(1)

	if next := r.start(1); isClosed(next) {
		t.Fatal("the next request starts canceled")
	}
}
