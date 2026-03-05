package cluster

import (
	"maps"
	"slices"
	"strings"
)

type NodeTags map[string]string

func (n NodeTags) String() string {
	keys := slices.Collect(maps.Keys(n))
	slices.Sort(keys)
	builder := strings.Builder{}
	for i, k := range keys {
		builder.WriteString(k)
		builder.WriteString(": ")
		builder.WriteString(n[k])
		if i != len(keys)-1 {
			builder.WriteString("\n")
		}
	}
	return builder.String()
}
