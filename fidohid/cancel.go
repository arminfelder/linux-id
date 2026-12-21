package fidohid

// cancelableRequest is the last CTAP2 request that Run sent to the handler.
type cancelableRequest struct {
	chanID   uint32
	canceled chan struct{} // nil when there is no request to cancel
}

func (r *cancelableRequest) start(chanID uint32) <-chan struct{} {
	r.chanID = chanID
	r.canceled = make(chan struct{})
	return r.canceled
}

// cancel ignores a channel that did not send the request. A client can repeat CANCEL.
func (r *cancelableRequest) cancel(chanID uint32) {
	if r.canceled == nil || r.chanID != chanID {
		return
	}
	close(r.canceled)
	r.canceled = nil
}
