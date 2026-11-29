// Package yamlstrict checks the keys of a YAML document before a strict
// decoder reads it. It closes holes that the decoder option KnownFields
// leaves open: null keys and merge tags.
//
// The decoder of go.yaml.in/yaml/v4 ignores a merge key "<<" that is the
// value of a section, and it does not compare a key with the merge tag or
// a null key with the known fields. A file can thus set a value through a
// key that KnownFields does not see.
package yamlstrict

import (
	"errors"
	"fmt"
	"strings"

	"go.yaml.in/yaml/v4"
)

const (
	mergeTag = "!!merge"
	nullTag  = "!!null"
)

// CheckKeys reads the first document of data and returns an error with
// one line for each finding:
//
//   - a key that is empty or null,
//   - a key that is not a single value,
//   - a merge tag on a key other than the plain key "<<",
//   - a merge key or a merge tag as a value.
//
// The plain merge key "<<" stays valid, as with go.yaml.in/yaml/v3.
// CheckKeys does not follow aliases. If data is not valid YAML, CheckKeys
// returns nil; the decoder of the caller reports that error. A message
// names the line and never a value.
func CheckKeys(data []byte) error {
	var doc yaml.Node
	if err := yaml.Unmarshal(data, &doc); err != nil {
		return nil
	}
	var findings []string
	walk(&doc, &findings)
	if len(findings) == 0 {
		return nil
	}
	return errors.New(strings.Join(findings, "\n"))
}

func walk(n *yaml.Node, findings *[]string) {
	add := func(n *yaml.Node, text string) {
		*findings = append(*findings, fmt.Sprintf("line %d: %s", n.Line, text))
	}
	switch n.Kind {
	case yaml.DocumentNode, yaml.SequenceNode:
		for _, c := range n.Content {
			walk(c, findings)
		}
	case yaml.MappingNode:
		for i := 0; i+1 < len(n.Content); i += 2 {
			k, v := n.Content[i], n.Content[i+1]
			switch {
			case k.Kind != yaml.ScalarNode:
				add(k, "a key must be a single value")
			case k.Tag == nullTag || k.Value == "":
				add(k, "a key is empty or null")
			case k.Tag == mergeTag && (k.Value != "<<" || k.Style&yaml.TaggedStyle != 0):
				add(k, `the merge tag is allowed only on the plain key "<<"`)
			}
			walk(v, findings)
		}
	case yaml.ScalarNode:
		if n.Tag == mergeTag {
			add(n, `a merge key "<<" or the merge tag is not allowed as a value`)
		}
	}
}
