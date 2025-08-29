//go:build ignore
// +build ignore

package time

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestLamportClock_New(t *testing.T) {
	t.Run("LamportClock 생성", func(t *testing.T) {
		clock := New()
		assert.Equal(t, 0, clock.Time())
	})
}

func TestLamportClock_Tick(t *testing.T) {
	clock := New()
	assert.Equal(t, 0, clock.Time())
	assert.Equal(t, 1, clock.Tick())
	assert.Equal(t, 2, clock.Tick())
	assert.Equal(t, 2, clock.Time())
}

func TestLamportClock_Update(t *testing.T) {
	tests := []struct {
		name         string
		currentTime  int
		remoteTime   int
		expectedTime in
	}{
		{
			name:         "원격 시간이 더 클 때",
			currentTime:  3,
			remoteTime:   5,
			expectedTime: 5,
		},
		{
			name:         "내 시간이 더 클 때",
			currentTime:  7,
			remoteTime:   5,
			expectedTime: 7,
		},
		{
			name:         "시간이 같을 때",
			currentTime:  5,
			remoteTime:   5,
			expectedTime: 5,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			clock := New()
			for i := 0; i < test.currentTime; i++ {
				clock.Tick()
			}
			assert.Equal(t, test.expectedTime, clock.Update(test.remoteTime))
		})
	}
}

func TestLamportClock_Scenario(t *testing.T) {
	// User A와 User B의 lamport
	clockA := New()
	clockB := New()

	// 1. User A가 로컬 작업 수행 (Tick)
	// 2. User B가 로컬 작업 수행 (Tick)
	// 3. User A가 메시지를 User B에게 전송
	//    - A는 Tick 수행
	//    - B는 A의 시간으로 Update
	// 4. 각 단계에서 시계 값이 올바른지 확인

	clockA.Tick()
	clockB.Tick()
	clockA.Tick()
	clockB.Update(clockA.Time())
	assert.Equal(t, 2, clockA.Time())
	assert.Equal(t, 2, clockB.Time())
}
