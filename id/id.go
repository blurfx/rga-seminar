//go:build ignore
// +build ignore

package id

/*
TODO: Node, Operation등에서 사용할 고유 ID 타입
  - Actor: ID를 만든 클라이언트
  - Clock: Actor의 로컬 시간
*/
type ID struct {
	// TODO impl
}

// New TODO: 새 ID 반환
func New(actor string, clock int) ID {
	// TODO impl
}

/*
Compare
TODO:
  - clock이 작은 노드가 먼저 생성되었다고 판단
  - clock이 같다면 actor를 사전순으로 비교
*/
func (i ID) Compare(other ID) int {
	// TODO impl
}

// Equal TODO: 두 ID가 같은지 비교 {
func (i ID) Equal(other ID) bool {
	// @TODO impl
}

// String TODO: ID를 actor:clock 형태의 문자열로 반환하기
func (i ID) String() string {
	// TODO: impl
}
