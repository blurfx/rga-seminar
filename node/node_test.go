//go:build ignore
// +build ignore

package node

import (
	"testing"

	"rga/id"

	"github.com/stretchr/testify/assert"
)

func TestNode_New(t *testing.T) {
	t.Run("Node 생성", func(t *testing.T) {
		node := New(id.New("user1", 5), 'A')
		assert.Equal(t, id.New("user1", 5), node.ID)
		assert.Equal(t, 'A', node.Content)
		assert.False(t, node.Tombstone)
		assert.Nil(t, node.Next)
		assert.Nil(t, node.Prev)
	})
}

func TestNode_Delete(t *testing.T) {
	t.Run("Node 삭제", func(t *testing.T) {
		node := New(id.New("user1", 5), 'A')
		node.Delete()
		assert.True(t, node.Tombstone)
		assert.Equal(t, 'A', node.Content)
		assert.Nil(t, node.Next)
		assert.Nil(t, node.Prev)
	})

	tests := []struct {
		name      string
		isDeleted bool
		expected  bool
	}{
		{
			name:      "삭제되지 않은 노드는 보임",
			isDeleted: false,
			expected:  true,
		},
		{
			name:      "삭제된 노드는 안 보임",
			isDeleted: true,
			expected:  false,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			node := New(id.New("user1", 5), 'A')
			if test.isDeleted {
				node.Delete()
			}
			assert.Equal(t, test.expected, !node.Tomestone)
		})
	}
}

func TestNode_InsertAfter(t *testing.T) {
	t.Run("중간에 노드 삽입", func(t *testing.T) {
		nodeA := New(id.New("user1", 0), 'A')
		nodeB := New(id.New("user1", 1), 'B')
		nodeC := New(id.New("user1", 2), 'C')
		nodeA.Next = nodeC
		nodeC.Prev = nodeA
		nodeA.InsertAfter(nodeB)
		assert.Equal(t, nodeB, nodeA.Next)
		assert.Equal(t, nodeA, nodeB.Prev)
	})

	t.Run("마지막에 노드 삽입", func(t *testing.T) {
		nodeA := New(id.New("user1", 0), 'A')
		nodeB := New(id.New("user1", 1), 'B')
		nodeA.InsertAfter(nodeB)
		assert.Equal(t, nodeB, nodeA.Next)
		assert.Equal(t, nodeA, nodeB.Prev)
		assert.Nil(t, nodeB.Next)
	})
}

func TestNode_String(t *testing.T) {
	tests := []struct {
		name     string
		node     *Node
		deleted  bool
		expected string
	}{
		{
			name:     "일반 노드",
			node:     New(id.New("user1", 5), 'A'),
			expected: "[user1:5]='A'",
		},

		{
			name:     "삭제된 노드",
			node:     New(id.New("user1", 5), 'A'),
			deleted:  true,
			expected: "[user1:5]='A'(deleted)",
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if test.deleted {
				test.node.Delete()
			}
			assert.Equal(t, test.expected, test.node.String())
		})
	}
}
