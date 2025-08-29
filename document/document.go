//go:build ignore
// +build ignore

package document

import (
	"rga/id"
	"rga/node"
	"rga/operation"
)

/*
TODO: RGA 문서. 각 클라이언트들은 각자의 Document를 가집니다.
  - Actor: 문서를 편집하는 클라이언트
  - Clock: 로컬에서 생성된 노드를 관리하기 위한 Lamport Clock
  - Head: 노드 링크드 리스트의 루트 노드 (sentinel node)
  - Nodes: ID로 노드를 찾기 위한 map
  - Children: ID로 각 노드의 자식들을 찾기 위한 map
  - Buffer: 아직 적용할 수 없는 Operation들을 임시로 저장하는 slice
*/
type Document struct {
	// TODO impl
}

/*
TODO: 새로운 RGA 문서를 생성
  - actor: 이 문서를 편집하는 클라이언트의 ID
*/
func New(actor string) *Document {
	// TODO impl
}

/*
TODO: 로컬 문서에 Node 삽입 후 새 Insert Operation 반환
  - 새 노드 생성
  - 노드를 삽입할 위치 찾기
  - 찾은 위치에 노드를 삽입
  - Insert Operation을 생성하여 반환
*/
func (d *Document) LocalInsert(parentID id.ID, content rune) (*operation.Operation, error) {
	// TODO impl
}

// LocalDelete는 로컬에서 문자를 삭제합니다.
// targetID: 삭제할 노드의 ID
// 반환값: 생성된 Operation
/*
TODO: 로컬 문서에서 Node 삭제 후 새 Delete Operation 반환
  - targetID로 노드를 찾습니다.
  - 노드가 없으면 에러 반환
  - 이미 삭제된 노드는 무시
  - Tombstone 처리
  - Delete Operation 생성하여 반환
*/
func (d *Document) LocalDelete(targetID id.ID) (*operation.Operation, error) {
	// TODO impl
}

/*
TODO: 단일 Operation을 문서에 적용
  - 내부적으로 Merge 메서드를 사용
*/
func (d *Document) ApplyOperation(op *operation.Operation) error {
	// TODO impl
}

/*
TODO: 동시에 삽입된 노드들 간의 충돌 해결
  - parentID: 삽입하려는 노드의 부모 ID
  - newNodeID: 삽입하려는 노드의 ID
  - parentID의 자식 노드들 중 newNodeID보다 작은 첫 번째 자식을 재귀적으로 찾기
  - 찾은 자식 노드가 없으면 parentID 반환
  - 찾은 자식 노드가 있으면 그 자식을 새로운 parentID로 하여 다시 재귀 호출
*/
func (d *Document) resolveConflict(parentID id.ID, newNodeID id.ID) id.ID {
	// TODO impl
}

/*
TODO: 충돌이 해결된 후 실제 삽입 위치를 찾기
  - parentNode를 기준으로 resolveConflict 호출
  - resolveConflict가 반환한 ID로 실제 부모 노드를 찾아 반환
  - 찾지 못하면 원래 parentNode 반환
*/
func (d *Document) findInsertPosition(parentNode *node.Node, newNodeID id.ID) *node.Node {
	// TODO impl
}

/*
TODO: 특정 Operation을 지금 처리할 수 있는지 확인
   - Insert의 경우 부모 노드가 있어야 함
   - Delete의 경우 항상 처리 가능 (없는 노드 삭제는 무시됨)
*/

func (d *Document) canProcessOperation(op *operation.Operation) bool {
	// TODO impl
}

/*
TODO: Operation들을 정렬하고 적용
  - Operations들 중 가장 최근 시간과 로컬 문서의 Lamport 비교 후 최근 시간으로 갱신
  - 버퍼에 있던 Operation들과 합쳐서 정렬
  - 정렬된 순서대로 적용
  - 처리할 수 없는 Operation은 버퍼에 다시 추가
*/
func (d *Document) Merge(operations []*operation.Operation) error {
	// TODO impl
}

/*
TODO: Operation을 문서에 적용
  - LocalInsert, LocalDelete와 동일한 방식으로 작동
  - 단 Insert인 경우 로컬 문서의 Clock을 증가시키지 않음 (원격 연산이므로)
*/
func (d *Document) applyOperation(op *operation.Operation) error {
	// TODO impl
}
