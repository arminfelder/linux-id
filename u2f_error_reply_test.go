package main

import (
	"context"
	"testing"

	"github.com/matejsmycka/linux-id/fidoauth"
	"github.com/matejsmycka/linux-id/fidohid"
	"github.com/matejsmycka/linux-id/statuscode"
)

func TestAuthenticate_UnknownCtrlGetsWrongData(t *testing.T) {
	s := newTestServer(t, &fakeVerifier{}, &fakePinentry{})
	appParam := rpIDHash("example.com")
	keyHandle, _, _, err := s.signer.RegisterKey(appParam[:])
	if err != nil {
		t.Fatalf("register key: %s", err)
	}

	const unknownCtrl = 0x05
	apdu := []byte{0x00, fidoauth.CmdAuthenticate, unknownCtrl, 0x00, 0x00, 0x00, 0x00}
	apdu = append(apdu, make([]byte, 32)...) // challenge
	apdu = append(apdu, appParam[:]...)
	apdu = append(apdu, byte(len(keyHandle)))
	apdu = append(apdu, keyHandle...)
	apdu = append(apdu, 0x00, 0x00)

	req, err := fidoauth.DecodeAuthenticatorRequest(apdu)
	if err != nil {
		t.Fatalf("decode: %s", err)
	}

	resp := &fakeResponder{}
	s.handleAuthenticate(context.Background(), resp, fidohid.AuthEvent{Req: req})
	if len(resp.u2f) != 1 || resp.lastU2F().status != statuscode.WrongData {
		t.Fatalf("got %+v, want one WrongData reply", resp.u2f)
	}
}
