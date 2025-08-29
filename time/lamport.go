//go:build ignore
// +build ignore

package time

/*
TODO: 이벤트의 순서를 관리하기 위한 LamportClock
  - time: 현재 lamport clock의 시간
  - mu: 동시성 제어를 위한 mutex
*/
type LamportClock struct {
	// TODO impl
}

/*
TODO: New  LamportClock 생성
*/
func New() *LamportClock {
	// TODO impl
}

/*
TODO: Tick은 로컬 이벤트가 발생했을 때 호출됩니다.
  - 시계를 1 증가시키고 새로운 시간을 반환합니다.
*/
func (lc *LamportClock) Tick() int {
	// TODO impl
}

/*
TODO: Update는 다른 노드로부터 메시지를 받았을 때 호출됩니다.
  - 받은 시간과 현재 시간 중 더 큰 값으로 갱신합니다.
*/
func (lc *LamportClock) Update(remoteTime int) int {
	// TODO impl
}

// TODO: Time은 현재 시간을 반환합니다.
func (lc *LamportClock) Time() int {
	// TODO impl
}
