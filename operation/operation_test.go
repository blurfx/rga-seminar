//go:build ignore
// +build ignore

package operation

import (
	"testing"

	"rga/id"

	"github.com/stretchr/testify/assert"
)

func TestOperation_NewInsert(t *testing.T) {
	t.Run("Insert Operation 생성", func(t *testing.T) {
		nodeID := id.New("user1", 6)
		parentID := id.New("user1", 5)
		content := 'B'

		op := NewInsertOperation(nodeID, parentID, content)

		assert.Equal(t, Insert, op.Type)
		assert.Equal(t, nodeID, op.ID)
		assert.Equal(t, parentID, op.ParentID)
		assert.Equal(t, content, op.Content)
	})
}

func TestOperation_NewDelete(t *testing.T) {
	t.Run("Delete Operation 생성", func(t *testing.T) {
		targetID := id.New("user1", 5)
		op := NewDeleteOperation(targetID)

		assert.Equal(t, Delete, op.Type)
		assert.Equal(t, targetID, op.ID)
	})
}

func TestOperation_TypeChecks(t *testing.T) {
	t.Run("Insert 타입 체크", func(t *testing.T) {
		op := NewInsertOperation(id.New("user1", 6), id.New("user1", 5), 'B')
		assert.Equal(t, Insert, op.Type)
	})

	t.Run("Delete 타입 체크", func(t *testing.T) {
		op := NewDeleteOperation(id.New("user1", 5))
		assert.Equal(t, Delete, op.Type)
	})
}

func TestOperation_String(t *testing.T) {
	t.Run("Insert Operation 출력", func(t *testing.T) {
		op := NewInsertOperation(id.New("user1", 6), id.New("user1", 5), 'B')
		str := op.String()
		assert.Contains(t, str, "Insert")
		assert.Contains(t, str, "B")
		assert.Contains(t, str, "user1:6")
		assert.Contains(t, str, "user1:5")
	})

	t.Run("Delete Operation 출력", func(t *testing.T) {
		op := NewDeleteOperation(id.New("user1", 5))
		str := op.String()
		assert.Contains(t, str, "Delete")
		assert.Contains(t, str, "user1:5")
	})
}
