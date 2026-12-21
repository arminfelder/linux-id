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
	return &assembler{}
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
