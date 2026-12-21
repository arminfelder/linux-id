package fidohid

import "log"

// CTAPHID_ERROR codes (CTAP 2.1 11.2.9.1.6).
const (
	errInvalidCmd     = 0x01
	errInvalidSeq     = 0x04
	errInvalidChannel = 0x0b
)

// broadcastChannel is only for CTAPHID_INIT, when the client has no channel.
const broadcastChannel uint32 = 0xffffffff

type message struct {
	chanID uint32
	cmd    CmdType
	data   []byte
}

// assembler joins the frames of one request.
type assembler struct {
	allocated map[uint32]bool // Run adds each channel that it allocates
	pending   *message        // nil when no request is in progress
	size      int
	nextSeq   byte
}

// add returns the message when pkt completes it.
// If the client must get a CTAPHID_ERROR, errCode is not zero.
func (a *assembler) add(pkt Packet) (msg *message, errCode byte) {
	if pkt.IsInitial {
		return a.start(pkt)
	}
	return a.extend(pkt)
}

func (a *assembler) start(pkt Packet) (*message, byte) {
	if !a.channelAllowed(pkt) {
		return nil, errInvalidChannel
	}
	if a.pending != nil {
		log.Print("new initial packet while pending packets still exist")
	}
	a.pending = &message{chanID: pkt.ChannelID, cmd: pkt.Command, data: pkt.Data}
	a.size = int(pkt.TotalSize)
	a.nextSeq = 0
	return a.takeIfComplete(), 0
}

func (a *assembler) channelAllowed(pkt Packet) bool {
	if pkt.ChannelID == broadcastChannel {
		return pkt.Command == CmdInit
	}
	return a.allocated[pkt.ChannelID]
}

func (a *assembler) extend(pkt Packet) (*message, byte) {
	// After an error, the client can still send the other frames of the request.
	// A reply to them would look like the reply to the next request.
	if a.pending == nil || pkt.ChannelID != a.pending.chanID {
		return nil, 0
	}
	if pkt.SeqNo != a.nextSeq {
		a.pending = nil
		return nil, errInvalidSeq
	}
	a.nextSeq++
	a.pending.data = append(a.pending.data, pkt.Data...)
	return a.takeIfComplete(), 0
}

func (a *assembler) takeIfComplete() *message {
	if len(a.pending.data) < a.size {
		return nil
	}
	msg := a.pending
	msg.data = msg.data[:a.size]
	a.pending = nil
	return msg
}
