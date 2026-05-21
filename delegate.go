package cluster

import (
	"fmt"
	"log/slog"

	"github.com/hashicorp/memberlist"
)

type delegate struct {
	tags       *NodeTags
	broadcasts *memberlist.TransmitLimitedQueue
	seen       *headerStore
	codec      *messageCodec
	msgOut     chan Message
}

// NodeMeta is used to retrieve meta-data about the current node
// when broadcasting an alive message. It's length is limited to
// the given byte size. This metadata is available in the Node structure.
func (d *delegate) NodeMeta(limit int) []byte {
	slog.Info("NodeMeta", "me", d.tags.String())
	res := d.tags.String()
	if len(res) > limit {
		panic(fmt.Sprintf("node tags len %d greater than limit: %d", len(res), limit))
	}
	return []byte(res)
}

// NotifyMsg is called when a user-data message is received.
// Care should be taken that this method does not block, since doing
// so would block the entire UDP packet receive loop. Additionally, the byte
// slice may be modified after the call returns, so it should be copied if needed.
func (d *delegate) NotifyMsg(buf []byte) {
	// If we didn't actually receive any data, then ignore it.
	if len(buf) == 0 {
		return
	}

	hdr, msg, err := d.codec.decode(buf)
	if err != nil {
		slog.Error("error parsing message", "err", err)
		return
	}

	slog.Debug("NotifyMsg", "me", d.tags.String(), "hdr", hdr)

	if ok := d.seen.store(hdr); !ok {
		slog.Info("skip already seen message", "header", hdr)
		return
	}

	if d.msgOut != nil {
		d.msgOut <- msg
	}

	slog.Debug("rebroadcast to others", "hdr", hdr)
	d.broadcast(buf)
}

// GetBroadcasts is called when user data messages can be broadcast.
// It can return a list of buffers to send. Each buffer should assume an
// overhead as provided with a limit on the total byte size allowed.
// The total byte size of the resulting data to send must not exceed
// the limit. Care should be taken that this method does not block,
// since doing so would block the entire UDP packet receive loop.
func (d *delegate) GetBroadcasts(overhead int, limit int) [][]byte {
	return d.broadcasts.GetBroadcasts(overhead, limit)
}

// Ставит широковещательное сообщение в очередь.
// **Важно** - очередность отправки не гарантируется, поскольку есть лимит на отправку в байтах и будут выбраны
// подходящие для отправки сообщения, что-бы максимально забить выданную квоту.
// TODO! Под капотом используется memberlist.TransmitLimitedQueue - возможно внутри пакета есть другие очереди,
// которые будут соблюдать очередность.
func (d *delegate) Broadcast(msg Message) (finished chan any) {
	return d.broadcast(d.codec.encode(typeBroadcast, msg))
}

func (d *delegate) broadcast(buf []byte) chan any {
	b := broadcast{
		finished: make(chan any, 1),
		message:  buf,
	}
	d.broadcasts.QueueBroadcast(&b)
	return b.finished
}

// LocalState is used for a TCP Push/Pull. This is sent to
// the remote side in addition to the membership information. Any
// data can be sent here. See MergeRemoteState as well. The `join`
// boolean indicates this is for a join instead of a push/pull.
func (d *delegate) LocalState(join bool) []byte {
	slog.Info("LocalState", "me", d.tags.String())
	return []byte(d.tags.String())
}

// MergeRemoteState is invoked after a TCP Push/Pull. This is the
// state received from the remote side and is the result of the
// remote side's LocalState call. The 'join'
// boolean indicates this is for a join instead of a push/pull.
func (d *delegate) MergeRemoteState(buf []byte, join bool) {
	slog.Info("MergeRemoteState", "me", d.tags.String(), "buf", buf, "join", join)
}
