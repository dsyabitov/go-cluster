package cluster

import (
	"fmt"
	"log"
	"math"
	"math/rand"
	"sync"
	"testing"
	"time"

	"github.com/bwmarrin/snowflake"
	"github.com/hashicorp/memberlist"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

var (
	usedPorts = make(map[int]any)
	rnd       = rand.New(rand.NewSource(time.Now().UnixNano()))
	msgChan   = make(chan Message)
)

const (
	retransmitMult = 3
)

func getNode(t *testing.T) *Node {
	t.Helper()
	var port int
	for {
		port = rnd.Intn(1000) + 3000
		if _, ok := usedPorts[port]; !ok {
			usedPorts[port] = struct{}{}
			break
		}
	}

	var node *memberlist.Memberlist

	snowflakeNode, err := snowflake.NewNode(int64(port - 3000))

	require.NoError(t, err)

	deleg := &delegate{
		tags: &NodeTags{
			"name":     fmt.Sprintf("node-%d", port),
			"lastSync": "",
		},
		broadcasts: &memberlist.TransmitLimitedQueue{
			NumNodes: func() int {
				return node.NumMembers()
			},
			RetransmitMult: int(retransmitMult * math.Log(6)),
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
	eventsChan := make(chan memberlist.NodeEvent, 100)

	cfg := memberlist.DefaultLocalConfig()
	cfg.BindPort = port
	cfg.Delegate = deleg
	cfg.Name = fmt.Sprintf("node-%d", port)
	cfg.Logger = log.Default()
	cfg.Events = &memberlist.ChannelEventDelegate{
		Ch: eventsChan,
	}
	node, err = memberlist.Create(cfg)
	require.NoError(t, err)
	return &Node{
		member:    node,
		delegate:  deleg,
		config:    cfg,
		codec:     deleg.codec,
		EventsOut: eventsChan,
	}
}

func peers(nodes []*Node) []string {
	res := make([]string, 0, len(nodes))
	for _, n := range nodes {
		res = append(res, fmt.Sprintf("%v:%d", n.member.LocalNode().Addr, n.member.LocalNode().Port))
	}
	return res
}

func getConnectedNodes(t *testing.T, count int) []*Node {
	t.Helper()
	if count < 2 {
		t.Error("Invalid argument")
	}

	res := make([]*Node, 0, count)

	res = append(res, getNode(t))

	for i := 1; i < count; i++ {
		n := getNode(t)
		_, err := n.member.Join(peers(res))
		require.NoError(t, err)
		res = append(res, n)
	}

	for i := 0; i < 10; i++ {
		if res[0].member.NumMembers() == len(res) { // ждем, пока все подключатся в кластер
			break
		}
		time.Sleep(500 * time.Millisecond)
	}

	assert.Equal(t, len(res), res[0].member.NumMembers()) // если не все подключились - фэйл

	return res
}

func TestConnect(t *testing.T) {
	nodes := getConnectedNodes(t, 3)
	time.Sleep(1 * time.Second)
	assert.Len(t, nodes, 3)
}

func TestSendBroadcast(t *testing.T) {
	const numNodes = 5
	nodes := getConnectedNodes(t, numNodes)

	n := nodes[0]
	f := n.delegate.Broadcast(&testStringMessage{fmt.Sprintf("Hello from %s", n.config.Name)})
	<-f

	gotMessages := 0
loop:
	for i := 0; i < len(nodes); i++ {
		select {
		case <-msgChan:
			gotMessages++
		case <-time.After(3 * time.Second):
			break loop
		}
	}

	assert.Equal(t, len(nodes), gotMessages)
}

func TestSendBestEfford(t *testing.T) {
	const numNodes = 2
	nodes := getConnectedNodes(t, numNodes)

	n := nodes[0]

	var i int
	var node *memberlist.Node
	for i, node = range n.member.Members() {
		if node.Name != n.member.LocalNode().Name {
			break
		}
	}

	err := n.SendBestEffort(n.member.Members()[i], &testStringMessage{"Hello my friend"})
	require.NoError(t, err)

	gotMessages := 0

	select {
	case <-msgChan:
		gotMessages++
	case <-time.After(3 * time.Second):
	}

	assert.Equal(t, 1, gotMessages)
}

func TestEvents(t *testing.T) {
	log.Println("Hello, ёпта!")
	const numNodes = 2
	nodes := getConnectedNodes(t, numNodes)
	time.Sleep(1 * time.Second)
	err := nodes[0].UpdateTag("lastSync", "tags updated", 1*time.Second)
	require.NoError(t, err)
	time.Sleep(1 * time.Second)
	// err = nodes[0].member.Leave(1 * time.Second)
	// require.NoError(t, err)

	var gotJoin, gotUpdate bool
	// var gotJoin, gotLeave, gotUpdate bool
loop:
	for {
		select {
		case evt := <-nodes[1].EventsOut:
			if evt.Event == memberlist.NodeJoin && evt.Node.Name == nodes[0].member.LocalNode().Name {
				gotJoin = true
				log.Println("got JOIN")
			}
			// if evt.Event == memberlist.NodeLeave && evt.Node.Name == nodes[0].member.LocalNode().Name {
			// 	gotLeave = true
			// }
			if evt.Event == memberlist.NodeUpdate && evt.Node.Name == nodes[0].member.LocalNode().Name {
				gotUpdate = true
				log.Println("got UPDATE")
			}
			// if gotJoin && gotLeave && gotUpdate {
			// 	break loop
			// }
			if gotJoin && gotUpdate {
				break loop
			}
		case <-time.After(3 * time.Second):
			t.Fail()
			break loop
		}
	}
}
