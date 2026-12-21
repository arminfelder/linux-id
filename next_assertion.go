package main

import (
	"context"
	"log"
	"time"

	"github.com/matejsmycka/linux-id/ctap2"
	"github.com/matejsmycka/linux-id/fidohid"
)

// nextAssertionTTL is the limit between two assertions (CTAP 2.1 6.3).
const nextAssertionTTL = 30 * time.Second

// nextAssertions is the state between GetAssertion and GetNextAssertion.
type nextAssertions struct {
	creds          []ctap2.StoredCredential // the newest is last
	rpIdHash       [32]byte
	clientDataHash []byte
	expires        time.Time
}

// handleGetNextAssertion does not ask the user. The approval of GetAssertion is for all accounts of the RP.
func (s *server) handleGetNextAssertion(ctx context.Context, token tokenResponder, evt fidohid.AuthEvent) {
	log.Print("got Ctap2Cmd GetNextAssertion")

	next := s.next
	if next == nil || len(next.creds) == 0 || time.Now().After(next.expires) {
		s.next = nil
		token.WriteCtap2Response(ctx, evt, ctap2.StatusNotAllowed, nil)
		return
	}

	last := len(next.creds) - 1
	cred := next.creds[last]
	next.creds = next.creds[:last]
	next.expires = time.Now().Add(nextAssertionTTL)

	encoded, err := s.signAssertion(next.rpIdHash, next.clientDataHash, cred.CredID, &cred, 1)
	if err != nil {
		log.Printf("GetNextAssertion err: %s", err)
		token.WriteCtap2Response(ctx, evt, ctap2.StatusOperationDenied, nil)
		return
	}
	token.WriteCtap2Response(ctx, evt, ctap2.StatusOK, encoded)
}
