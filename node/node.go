//go:build ignore
// +build ignore

package node

import (
	"rga/id"
)

/*
TODO: 문서를 구성하는 노드
  - ID: 노드의 고유 식별자
  - Content: 노드가 담고 있는 문자
  - Tombstone: 논리적 삭제 여부
  - Next, Prev: 연결 리스트 구조를 위한 포인터
*/
type Node struct {
	// TODO impl
}

func New(nodeID id.ID, content rune) *Node {
	// TODO: impl
}

/*
TODO: Delete는 노드를 논리적으로 삭제 (tombstone).
*/
func (n *Node) Delete() {
	// TODO impl
}

/*
TODO: InsertAfter는 현재 노드 다음에 새 노드를 삽입
  - Linked List의 삽입 연산과 동일

Before: A <-> C
-> A.InsertAfter(B)
After:  A <-> B <-> C
*/
func (n *Node) InsertAfter(newNode *Node) {
	// TODO: impl
}

/*
TODO: Node를 문자열로 표현하고 반환
  - 일반 노드: "[user1:5]='A'"
  - Tombstone: "[user1:5]='A'(deleted)"
*/
func (n *Node) String() string {
	// TODO impl
}
