package fidohid

import (
	"bytes"
	"context"
	"encoding/binary"
	"testing"
	"time"

	"github.com/psanford/uhid"
)

// frameSink gives each frame that the token writes to the test.
type frameSink chan []byte

func (s frameSink) WriteEvent(i interface{}) error {
	req := i.(uhid.Input2Request)
	s <- append([]byte(nil), req.Data[:req.DataSize]...)
	return nil
}

func (s frameSink) next(t *testing.T) []byte {
	t.Helper()
	select {
	case frame := <-s:
		return frame
	case <-time.After(time.Second):
		t.Fatal("the token sent no frame")
		return nil
	}
}

// pingClient is a client with an allocated channel on a token that runs.
type pingClient struct {
	toToken   chan uhid.Event
	fromToken frameSink
	chanID    uint32
}

func newPingClient(t *testing.T) *pingClient {
	t.Helper()
	ctx, cancel := context.WithCancel(context.Background())
	t.Cleanup(cancel)

	c := &pingClient{
		toToken:   make(chan uhid.Event),
		fromToken: make(frameSink, 8),
		chanID:    0xffffffff, // broadcast channel, for CTAPHID_INIT
	}
	token := &SoftToken{device: c.fromToken, evtChan: c.toToken, authEvent: make(chan AuthEvent)}
	go token.Run(ctx)

	c.send(CmdInit, make([]byte, 8))
	initReply := c.fromToken.next(t)
	c.chanID = binary.BigEndian.Uint32(initReply[7+8:]) // after the header and the nonce
	return c
}

// send writes one request. A uhid output event has a report number before each frame.
func (c *pingClient) send(cmd CmdType, data []byte) {
	first := data[:min(len(data), initialPacketDataLen)]
	rest := data[len(first):]
	frame := frameInit{
		ChannelID:       c.chanID,
		Command:         uint8(cmd) | frameTypeInit,
		Data:            first,
		TotalPayloadLen: uint16(len(data)),
	}
	c.sendFrame(frame.Marshal())

	for seq := uint8(0); len(rest) > 0; seq++ {
		chunk := rest[:min(len(rest), contPacketDataLen)]
		rest = rest[len(chunk):]
		cont := frameCont{ChannelID: c.chanID, SeqNo: seq, Data: chunk}
		c.sendFrame(cont.Marshal())
	}
}

func (c *pingClient) sendFrame(frame []byte) {
	c.toToken <- uhid.Event{Type: uhid.Output, Data: append([]byte{0}, frame...)}
}

func (c *pingClient) readReply(t *testing.T) (cmd byte, payload []byte) {
	t.Helper()
	first := c.fromToken.next(t)
	size := int(binary.BigEndian.Uint16(first[5:]))
	payload = first[7:]
	for len(payload) < size {
		payload = append(payload, c.fromToken.next(t)[5:]...)
	}
	return first[4], payload[:size]
}

func TestPing_EchoesPayload(t *testing.T) {
	tests := map[string][]byte{
		"empty":           {},
		"one frame":       []byte("linux-id"),
		"multiple frames": bytes.Repeat([]byte{0xab}, 200),
	}
	for name, payload := range tests {
		t.Run(name, func(t *testing.T) {
			client := newPingClient(t)
			client.send(CmdPing, payload)

			cmd, echo := client.readReply(t)
			if cmd != uint8(CmdPing)|frameTypeInit {
				t.Errorf("reply command = 0x%02x, want PING", cmd)
			}
			if !bytes.Equal(echo, payload) {
				t.Errorf("echo = %x, want %x", echo, payload)
			}
		})
	}
}
