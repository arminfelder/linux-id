package fidohid

import (
	"bytes"
	"testing"
)

const testChan = 1

func initialFrame(chanID uint32, cmd CmdType, size int) Packet {
	return Packet{
		ChannelID: chanID,
		IsInitial: true,
		Command:   cmd,
		TotalSize: uint16(size),
		Data:      bytes.Repeat([]byte{0xaa}, initialPacketDataLen),
	}
}

func contFrame(chanID uint32, seq byte) Packet {
	return Packet{ChannelID: chanID, SeqNo: seq, Data: bytes.Repeat([]byte{seq}, contPacketDataLen)}
}

func newTestAssembler() *assembler {
	return &assembler{allocated: map[uint32]bool{testChan: true}}
}

func mustWait(t *testing.T, a *assembler, pkt Packet) {
	t.Helper()
	if msg, errCode := a.add(pkt); msg != nil || errCode != 0 {
		t.Fatalf("add = %v, error 0x%02x; want no result", msg, errCode)
	}
}

func TestAssembler_JoinsFrames(t *testing.T) {
	a := newTestAssembler()
	size := initialPacketDataLen + contPacketDataLen + 1
	mustWait(t, a, initialFrame(testChan, CmdCbor, size))
	mustWait(t, a, contFrame(testChan, 0))

	msg, errCode := a.add(contFrame(testChan, 1))
	if msg == nil || errCode != 0 {
		t.Fatalf("add = %v, error 0x%02x; want a message", msg, errCode)
	}
	want := bytes.Repeat([]byte{0xaa}, initialPacketDataLen)
	want = append(want, bytes.Repeat([]byte{0}, contPacketDataLen)...)
	want = append(want, 1)
	if msg.chanID != testChan || msg.cmd != CmdCbor || !bytes.Equal(msg.data, want) {
		t.Errorf("wrong message: %+v", msg)
	}
}

func TestAssembler_WrongSequenceAbortsRequest(t *testing.T) {
	a := newTestAssembler()
	size := initialPacketDataLen + 3*contPacketDataLen
	mustWait(t, a, initialFrame(testChan, CmdCbor, size))

	if _, errCode := a.add(contFrame(testChan, 1)); errCode != errInvalidSeq {
		t.Fatalf("error = 0x%02x, want ERR_INVALID_SEQ", errCode)
	}
	mustWait(t, a, contFrame(testChan, 2))

	if msg, _ := a.add(initialFrame(testChan, CmdCbor, 1)); msg == nil {
		t.Error("the next request was not accepted")
	}
}

func TestAssembler_IgnoresContinuationFromOtherChannel(t *testing.T) {
	a := newTestAssembler()
	mustWait(t, a, initialFrame(testChan, CmdCbor, initialPacketDataLen+1))
	mustWait(t, a, contFrame(testChan+1, 0))

	if msg, _ := a.add(contFrame(testChan, 0)); msg == nil {
		t.Error("the frame from the other channel changed the request")
	}
}

func TestAssembler_ChecksChannel(t *testing.T) {
	tests := []struct {
		name   string
		chanID uint32
		cmd    CmdType
		want   byte
	}{
		{"allocated", testChan, CmdCbor, 0},
		{"not allocated", testChan + 1, CmdCbor, errInvalidChannel},
		{"init on not allocated", testChan + 1, CmdInit, errInvalidChannel},
		{"init on broadcast", broadcastChannel, CmdInit, 0},
		{"other command on broadcast", broadcastChannel, CmdCbor, errInvalidChannel},
		{"reserved channel 0", 0, CmdCbor, errInvalidChannel},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			msg, errCode := newTestAssembler().add(initialFrame(tt.chanID, tt.cmd, 8))
			if errCode != tt.want {
				t.Errorf("error = 0x%02x, want 0x%02x", errCode, tt.want)
			}
			if accepted := msg != nil; accepted != (tt.want == 0) {
				t.Errorf("accepted = %v", accepted)
			}
		})
	}
}

func TestAssembler_ForeignRequestKeepsPendingRequest(t *testing.T) {
	a := newTestAssembler()
	mustWait(t, a, initialFrame(testChan, CmdCbor, initialPacketDataLen+1))
	if _, errCode := a.add(initialFrame(testChan+1, CmdCbor, 1)); errCode != errInvalidChannel {
		t.Fatalf("error = 0x%02x, want ERR_INVALID_CHANNEL", errCode)
	}
	if msg, _ := a.add(contFrame(testChan, 0)); msg == nil {
		t.Error("the pending request was lost")
	}
}
