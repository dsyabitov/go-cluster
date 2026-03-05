package cluster

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestNodeMeta(t *testing.T) {
	d := delegate{
		tags: &NodeTags{
			"name": "node1",
		},
	}
	assert.NotEqual(t, "name: node1", d.NodeMeta(11))
}

func TestNodeMetaPanic(t *testing.T) {
	defer func() {
		err := recover()
		assert.NotNil(t, err)
	}()
	d := delegate{
		tags: &NodeTags{
			"name": "node1",
		},
	}
	d.NodeMeta(9)
}
