package cluster

import (
	"log"
	"strconv"
	"sync"
	"time"

	"github.com/bwmarrin/snowflake"
	"github.com/hashicorp/memberlist"
)

var (
	DefaultRetransmitMult = 3
	DefaultChanLen        = 100
)

/**
* TODO! Добавить пару функций - JoinInKube and NewKubeNode
 */

type Node struct {
	member      *memberlist.Memberlist
	delegate    *delegate
	config      *memberlist.Config
	codec       *messageCodec
	EventsOut   chan memberlist.NodeEvent
	MessagesOut chan Message
}

func (n *Node) Broadcast(msg Message) (finished chan any) {
	return n.delegate.Broadcast(msg)
}

func (n *Node) SendBestEffort(to *memberlist.Node, msg Message) error {
	return n.member.SendBestEffort(to, n.codec.encode(typeAddressed, msg))
}

func (n *Node) Join(peers []string) (numNodesInJoined int, err error) {
	return n.member.Join(peers)
}

func (n *Node) Members() []*memberlist.Node {
	return n.member.Members()
}

func (n *Node) UpdateTag(key, value string, timeout time.Duration) error {
	(*n.delegate.tags)[key] = value
	(*n.delegate.tags)["last_update"] = strconv.Itoa(int(time.Now().UnixMilli()))
	return n.member.UpdateNode(timeout)
}

func (n *Node) Tags() NodeTags {
	return *n.delegate.tags
}

func NewNode(ID int64, port int, name string) (*Node, error) {
	eventsChan := make(chan memberlist.NodeEvent, DefaultChanLen)
	msgChan := make(chan Message, DefaultChanLen)

	var node *memberlist.Memberlist

	snowflakeNode, err := snowflake.NewNode(ID)
	if err != nil {
		return nil, err
	}

	deleg := &delegate{
		tags: &NodeTags{
			"name": name,
		},
		broadcasts: &memberlist.TransmitLimitedQueue{
			NumNodes: func() int {
				return node.NumMembers()
			},
			RetransmitMult: DefaultRetransmitMult,
		},
		seen: &headerStore{
			headers: map[int64]messageHeader{},
			times:   []int64{},
			ttl:     0,
			gcSleep: 0,
			m:       sync.Mutex{},
		},
		codec: &messageCodec{
			node: snowflakeNode,
		},
		msgOut: msgChan,
	}

	cfg := memberlist.DefaultLocalConfig()
	cfg.BindPort = port
	cfg.Delegate = deleg
	cfg.Name = name
	cfg.Logger = log.Default()
	cfg.Events = &memberlist.ChannelEventDelegate{
		Ch: eventsChan,
	}
	node, err = memberlist.Create(cfg)
	if err != nil {
		return nil, err
	}
	return &Node{
		member:      node,
		delegate:    deleg,
		config:      cfg,
		codec:       deleg.codec,
		EventsOut:   eventsChan,
		MessagesOut: msgChan,
	}, nil
}
