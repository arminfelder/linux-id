package main

import (
	"context"
	"testing"
	"time"

	cbor "github.com/fxamacker/cbor/v2"
	"github.com/matejsmycka/linux-id/ctap2"
	"github.com/matejsmycka/linux-id/fidohid"
)

const nextRP = "example.com"

func newServerWithPasskeys(t *testing.T, users ...string) (*server, *fakeVerifier) {
	t.Helper()
	verifier := &fakeVerifier{}
	s := newTestServer(t, verifier, &fakePinentry{})
	for _, user := range users {
		registerCred(t, s, nextRP, "Example", user, true)
	}
	verifier.callCount = 0
	return s, verifier
}

func sendCtap2(s *server, cmd byte, payload []byte) ctap2Write {
	resp := &fakeResponder{}
	s.handleCtap2(context.Background(), resp, fidohid.AuthEvent{RawCbor: append([]byte{cmd}, payload...)})
	return resp.lastCtap2()
}

// checkAssertion checks the user and numberOfCredentials. A wantCount of 0 means that the field is absent.
func checkAssertion(t *testing.T, reply ctap2Write, wantUser string, wantCount int) {
	t.Helper()
	if reply.status != ctap2.StatusOK {
		t.Fatalf("status = 0x%02x, want OK", reply.status)
	}
	var assertion struct {
		User struct {
			ID []byte `cbor:"id"`
		} `cbor:"4,keyasint"`
		Count int `cbor:"5,keyasint"`
	}
	if err := cbor.Unmarshal(reply.data, &assertion); err != nil {
		t.Fatalf("decode assertion: %s", err)
	}
	if got := string(assertion.User.ID); got != wantUser {
		t.Errorf("user = %q, want %q", got, wantUser)
	}
	if assertion.Count != wantCount {
		t.Errorf("numberOfCredentials = %d, want %d", assertion.Count, wantCount)
	}
}

func checkNotAllowed(t *testing.T, s *server) {
	t.Helper()
	if reply := sendCtap2(s, ctap2.CmdGetNextAssertion, nil); reply.status != ctap2.StatusNotAllowed {
		t.Errorf("GetNextAssertion status = 0x%02x, want NOT_ALLOWED", reply.status)
	}
}

func TestGetNextAssertion_ReturnsAllAccountsNewestFirst(t *testing.T) {
	s, verifier := newServerWithPasskeys(t, "alice", "bob", "carol")

	first := sendCtap2(s, ctap2.CmdGetAssertion, makeAssertionCBOR(t, nextRP, nil, nil))
	checkAssertion(t, first, "carol", 3)
	checkAssertion(t, sendCtap2(s, ctap2.CmdGetNextAssertion, nil), "bob", 0)
	checkAssertion(t, sendCtap2(s, ctap2.CmdGetNextAssertion, nil), "alice", 0)
	checkNotAllowed(t, s)

	if verifier.callCount != 1 {
		t.Errorf("the user was asked %d times, want 1", verifier.callCount)
	}
}

func TestGetNextAssertion_NotAllowedForOneAccount(t *testing.T) {
	s, _ := newServerWithPasskeys(t, "alice")
	checkNotAllowed(t, s)

	reply := sendCtap2(s, ctap2.CmdGetAssertion, makeAssertionCBOR(t, nextRP, nil, nil))
	checkAssertion(t, reply, "alice", 0)
	checkNotAllowed(t, s)
}

func TestGetNextAssertion_NotAllowedAfterOtherCommand(t *testing.T) {
	s, _ := newServerWithPasskeys(t, "alice", "bob")
	sendCtap2(s, ctap2.CmdGetAssertion, makeAssertionCBOR(t, nextRP, nil, nil))
	sendCtap2(s, ctap2.CmdGetInfo, nil)
	checkNotAllowed(t, s)
}

func TestGetNextAssertion_NotAllowedAfterTimeout(t *testing.T) {
	s, _ := newServerWithPasskeys(t, "alice", "bob")
	sendCtap2(s, ctap2.CmdGetAssertion, makeAssertionCBOR(t, nextRP, nil, nil))
	s.next.expires = time.Now().Add(-time.Second)
	checkNotAllowed(t, s)
}
