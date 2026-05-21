package cluster

import (
	"encoding/json"
)

type NodeTags map[string]string

func (n NodeTags) String() string {
	res, err := json.Marshal(n)
	if err != nil {
		panic(err)
	}
	return string(res)
}

func (n NodeTags) FromString(str string) (NodeTags, error) {
	res := NodeTags{}
	err := json.Unmarshal([]byte(str), &res)
	if err != nil {
		return nil, err
	}
	return res, nil
}
