//go:build ignore
// +build ignore

package operation

import "rga/id"

// TODO: insert, delete에 대한 OperationType 추가

/*
TODO: Document에 대한 변경 사항을 담은 Operation 구조체
  - OperationType: Insert 또는 Delete
  - ID: 이 Operation의 ID
  - ParentID: 이 Operation보다 먼저 적용되어야 하는 Operation의 ID
  - Content: Insert Operation이 삽입할 문자
*/
type Operation struct {
	// TODO impl
}

// TODO: Insert Operation 생성 및 반환
func NewInsertOperation(nodeID id.ID, parentID id.ID, content rune) *Operation {
	// TODO impl
}

// TODO: Delete Operation 생성 및 반환
func NewDeleteOperation(targetID id.ID) *Operation {
	// TODO impl
}

/*
TODO: Compare는 두 Operation의 순서 비교
  - 같은 ID에서 Insert가 Delete보다 우선
  - 그 외의 경우 ID로 비교
*/
func (op *Operation) Compare(other *Operation) int {
	// TODO impl
}
