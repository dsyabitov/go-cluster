package cluster

import "github.com/hashicorp/memberlist"

type Node struct {
	member   *memberlist.Memberlist
	delegate *delegate
	config   *memberlist.Config
	codec    *messageCodec
	events   chan memberlist.NodeEvent
}

func (n *Node) Broadcast(msg Message) (finished chan any) {
	return n.delegate.Broadcast(msg)
}

func (n *Node) SendBestEffort(to *memberlist.Node, msg Message) error {
	return n.member.SendBestEffort(to, n.codec.encode(typeAddressed, msg))
}
