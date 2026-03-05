package cluster

import (
	"context"
	"sync"
	"testing"
	"time"

	"github.com/bwmarrin/snowflake"
	"github.com/stretchr/testify/require"
)

func getPreparedHeader(id int64) messageHeader {
	res := messageHeader{
		version:  currentVersion,
		sendType: typeBroadcast,
		msgID:    0o1,
		ID:       id,
	}
	return res
}

func TestHeaderStore(t *testing.T) {
	s := headerStore{
		ttl:     2,
		gcSleep: 1,
		headers: map[int64]messageHeader{},
		times:   []int64{},
		m:       sync.Mutex{},
	}
	ctx := context.Background()
	s.startGC(ctx)

	n, err := snowflake.NewNode(1)
	require.NoError(t, err)

	id := n.Generate()

	h := getPreparedHeader(id.Int64())
	stored := s.store(h)
	require.True(t, stored)
	stored = s.store(h)
	require.False(t, stored)
	time.Sleep(2 * time.Second)

	stored = s.store(h)
	require.True(t, stored)
}

func TestHeadersStoreClean(t *testing.T) {
	s := headerStore{
		ttl:     2,
		gcSleep: 1,
		headers: map[int64]messageHeader{},
		times:   []int64{},
		m:       sync.Mutex{},
	}

	n, err := snowflake.NewNode(1)
	require.NoError(t, err)

	s.store(getPreparedHeader(n.Generate().Int64()))
	time.Sleep(1 * time.Second)
	idDelete := n.Generate()
	s.store(getPreparedHeader(idDelete.Int64()))
	time.Sleep(1 * time.Second)
	idKeep1 := n.Generate()
	idKeep2 := n.Generate()
	s.store(getPreparedHeader(idKeep1.Int64()))
	s.store(getPreparedHeader(idKeep2.Int64()))
	s.clean()

	require.True(t, s.store(getPreparedHeader(idDelete.Int64())))
	require.False(t, s.store(getPreparedHeader(idKeep1.Int64())))
	require.False(t, s.store(getPreparedHeader(idKeep2.Int64())))
}
