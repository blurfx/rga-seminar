//go:build ignore
// +build ignore

package document

import (
	"testing"

	"rga/id"
	"rga/operation"

	"github.com/stretchr/testify/assert"
)

func TestDocument_New(t *testing.T) {
	doc := New("user1")
	assert.Equal(t, "user1", doc.Actor)
	assert.Equal(t, 0, doc.Clock.Time())
	assert.NotNil(t, doc.Head)
	assert.Equal(t, doc.Head, doc.Nodes[doc.Head.ID.String()])
	assert.NotNil(t, doc.Children)
	assert.NotNil(t, doc.Children[doc.Head.ID.String()])
}

func TestDocument_LocalInsert(t *testing.T) {
	t.Run("마지막에 문자 삽입", func(t *testing.T) {
		doc := New("user1")
		var content = []rune{'H', 'E', 'L', 'L', 'O'}
		op, err := doc.LocalInsert(doc.Head.ID, 'H')
		assert.NoError(t, err)

		lastID := op.ID
		for _, c := range content[1:] {
			op, err = doc.LocalInsert(lastID, c)
			assert.NoError(t, err)
			lastID = op.ID
		}
		assert.Equal(t, "HELLO", doc.GetText())
	})

	t.Run("중간에 문자 삽입", func(t *testing.T) {
		doc := New("user1")
		opA, err := doc.LocalInsert(doc.Head.ID, 'A')
		assert.NoError(t, err)
		_, err = doc.LocalInsert(opA.ID, 'C')
		assert.NoError(t, err)
		_, err = doc.LocalInsert(opA.ID, 'B')
		assert.NoError(t, err)

		// (user1:2)가 (user1:3)보다 사전순으로 작으므로 먼저 위치함
		assert.Equal(t, "ABC", doc.GetText())
	})

	t.Run("존재하지 않는 노드 뒤에는 삽입 불가", func(t *testing.T) {
		doc := New("user1")
		_, err := doc.LocalInsert(id.New("user2", 1), 'A')
		assert.Error(t, err)
	})
}

func TestDocument_LocalDelete(t *testing.T) {
	t.Run("문자 삭제", func(t *testing.T) {
		doc := New("user1")

		// HELLO 삽입
		opH, err := doc.LocalInsert(doc.Head.ID, 'H')
		assert.NoError(t, err)
		opE, err := doc.LocalInsert(opH.ID, 'E')
		assert.NoError(t, err)
		opL1, err := doc.LocalInsert(opE.ID, 'L')
		assert.NoError(t, err)
		opL2, err := doc.LocalInsert(opL1.ID, 'L')
		assert.NoError(t, err)
		_, err = doc.LocalInsert(opL2.ID, 'O')
		assert.NoError(t, err)

		// E 삭제 후 'HLLO' 확인
		_, err = doc.LocalDelete(opE.ID)
		assert.NoError(t, err)
		assert.Equal(t, "HLLO", doc.GetText())

		// 삭제된 노드는 Tombstone으로 남아있어야함
		deletedNode := doc.Head.Next.Next
		assert.Equal(t, 'E', deletedNode.Content)
		assert.True(t, deletedNode.Tombstone)
	})

	t.Run("이미 삭제된 노드 삭제 시도", func(t *testing.T) {
		doc := New("user1")
		opH, err := doc.LocalInsert(doc.Head.ID, 'H')
		assert.NoError(t, err)
		opE, err := doc.LocalInsert(opH.ID, 'E')
		assert.NoError(t, err)

		_, err = doc.LocalDelete(opE.ID)
		assert.NoError(t, err)

		_, err = doc.LocalDelete(opE.ID)
		assert.Error(t, err)
	})
}

func TestDocument_ApplyOperation(t *testing.T) {
	t.Run("원격 Insert Operation 적용", func(t *testing.T) {
		docA := New("user1")
		docB := New("user2")

		// A에서 "HI" 입력
		opH, err := docA.LocalInsert(docA.Head.ID, 'H')
		assert.NoError(t, err)
		opI, err := docA.LocalInsert(opH.ID, 'I')
		assert.NoError(t, err)

		// B에 Operation 적용
		err = docB.ApplyOperation(opH)
		assert.NoError(t, err)
		err = docB.ApplyOperation(opI)
		assert.NoError(t, err)

		assert.Equal(t, "HI", docB.GetText())
	})

	t.Run("원격 Delete Operation 적용", func(t *testing.T) {
		docA := New("user1")
		docB := New("user2")

		// user1이 "HELLO" 입력
		ops := [](*operation.Operation){}
		lastID := docA.Head.ID
		for _, c := range []rune{'H', 'E', 'L', 'L', 'O'} {
			op, err := docA.LocalInsert(lastID, c)
			assert.NoError(t, err)
			ops = append(ops, op)
			lastID = op.ID
		}

		// user2에 user1 문서 동기화
		for _, op := range ops {
			err := docB.ApplyOperation(op)
			assert.NoError(t, err)
		}

		// user1이 E 삭제
		deleteOp, err := docA.LocalDelete(ops[1].ID) // E의 ID
		assert.NoError(t, err)

		// B에 Delete 적용
		err = docB.ApplyOperation(deleteOp)
		assert.NoError(t, err)

		// 둘 다 "HLLO"로 수렴
		assert.Equal(t, "HLLO", docB.GetText())
		assert.Equal(t, docA.GetText(), docB.GetText())
	})

	t.Run("동시 삽입 충돌 해결", func(t *testing.T) {
		docA := New("user1")
		docB := New("user2")

		// user1이 "A" 입력 후 user2 동기화
		opAA, err := docA.LocalInsert(docA.Head.ID, 'A')
		assert.NoError(t, err)
		err = docB.ApplyOperation(opAA)
		assert.NoError(t, err)

		// user1은 A 뒤에 'B' 삽입
		opAB, err := docA.LocalInsert(opAA.ID, 'B')
		assert.NoError(t, err)

		// user2는 A 뒤에 'C' 삽입
		opBC, err := docB.LocalInsert(opAA.ID, 'C')
		assert.NoError(t, err)

		// 서로 문서 동기화
		err = docA.ApplyOperation(opBC)
		assert.NoError(t, err)
		err = docB.ApplyOperation(opAB)
		assert.NoError(t, err)

		// 두 문서가 같은 상태로 수렴
		assert.Equal(t, docA.GetText(), docB.GetText())
		assert.Equal(t, "ACB", docA.GetText())
		assert.Equal(t, "ACB", docB.GetText())

		// user1이 A 뒤에 'D' 삽입
		opAD, err := docA.LocalInsert(opAA.ID, 'D')
		assert.NoError(t, err)

		// user2 문서 동기화
		err = docB.ApplyOperation(opAD)
		assert.NoError(t, err)

		// 두 문서가 같은 상태로 수렴
		assert.Equal(t, docA.GetText(), docB.GetText())
		assert.Equal(t, "ADCB", docA.GetText())
	})
}

func TestDocument_Complex(t *testing.T) {
	t.Run("다중 사용자 편집 - 로컬 상태", func(t *testing.T) {
		// 3명의 사용자
		docA := New("user1")
		docB := New("user2")
		docC := New("user3")

		// user1이 'X' 삽입
		opX, err := docA.LocalInsert(docA.Head.ID, 'X')
		assert.NoError(t, err)

		// user2, user3 동기화
		err = docB.Merge([]*operation.Operation{opX})
		assert.NoError(t, err)
		err = docC.Merge([]*operation.Operation{opX})
		assert.NoError(t, err)

		// 각자 "X" 뒤에 문자 삽입
		opA, err := docA.LocalInsert(opX.ID, 'A')
		assert.NoError(t, err)
		opB, err := docB.LocalInsert(opX.ID, 'B')
		assert.NoError(t, err)
		opC, err := docC.LocalInsert(opX.ID, 'C')
		assert.NoError(t, err)

		// 모든 문서가 서로의 Operation을 교환하여 동기화
		err = docA.Merge([]*operation.Operation{opB, opC})
		assert.NoError(t, err)

		err = docB.Merge([]*operation.Operation{opA, opC})
		assert.NoError(t, err)

		err = docC.Merge([]*operation.Operation{opA, opB})
		assert.NoError(t, err)

		// 모든 문서가 같은 상태로 수렴
		expected := "XCBA"
		assert.Equal(t, docA.GetText(), expected)
		assert.Equal(t, docA.GetText(), expected)
		assert.Equal(t, docA.GetText(), expected)
	})
}
