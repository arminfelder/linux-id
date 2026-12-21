package main

import (
	"context"
	"testing"
	"time"

	"github.com/matejsmycka/linux-id/ctap2"
	"github.com/matejsmycka/linux-id/fidohid"
)

func TestCancel_EndsRequestThatWaitsForUser(t *testing.T) {
	const rpID = "example.com"
	verifier := &fakeVerifier{}
	s := newTestServer(t, verifier, &fakePinentry{})
	credID := registerCred(t, s, rpID, "Example", "alice", false)
	allowList := []ctap2.CredDescriptor{{Type: "public-key", ID: credID}}

	userNeverAnswers := make(chan struct{})
	defer close(userNeverAnswers)
	verifier.blockUntil = userNeverAnswers

	requests := map[string][]byte{
		"MakeCredential": append([]byte{ctap2.CmdMakeCredential}, makeMakeCredCBOR(t, rpID, "Example", "bob", false, false)...),
		"GetAssertion":   append([]byte{ctap2.CmdGetAssertion}, makeAssertionCBOR(t, rpID, allowList, nil)...),
	}
	for name, request := range requests {
		t.Run(name, func(t *testing.T) {
			canceled := make(chan struct{})
			close(canceled)
			ctx, stop := context.WithTimeout(context.Background(), 2*time.Second)
			defer stop()

			resp := &fakeResponder{}
			s.handleCtap2(ctx, resp, fidohid.AuthEvent{RawCbor: request, Canceled: canceled})
			if len(resp.ctap2) != 1 || resp.lastCtap2().status != ctap2.StatusKeepaliveCancel {
				t.Errorf("replies = %+v, want one KEEPALIVE_CANCEL", resp.ctap2)
			}
		})
	}
}
