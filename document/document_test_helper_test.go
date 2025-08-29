//go:build ignore
// +build ignore

package document

import (
	"strings"
)

func (d *Document) GetText() string {
	var sb strings.Builder
	for n := d.Head.Next; n != nil; n = n.Next {
		if !n.Tombstone {
			sb.WriteRune(n.Content)
		}
	}
	return sb.String()
}
