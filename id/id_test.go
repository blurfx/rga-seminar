//go:build ignore
// +build ignore

package id

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestID_New(t *testing.T) {
	t.Run("actor와 lamport 값 체크", func(t *testing.T) {
		id := New("user1", 9)
		assert.Equal(t, "user1", id.Actor)
		assert.Equal(t, 9, id.Clock)
	})
}

func TestID_Compare(t *testing.T) {
	tests := []struct {
		name     string
		id1      ID
		id2      ID
		expected int
	}{
		{
			name:     "clock이 작은 ID가 먼저",
			id1:      New("user1", 1),
			id2:      New("user1", 2),
			expected: -1,
		},
		{
			name:     "clock이 작은 ID가 먼저 (역역)",
			id1:      New("user1", 2),
			id2:      New("user1", 1),
			expected: 1,
		},
		{
			name:     "clock이 같고 actor가 다른 경우",
			id1:      New("user1", 1),
			id2:      New("user2", 1),
			expected: -1,
		},
		{
			name:     "완전히 같은 ID",
			id1:      New("user1", 1),
			id2:      New("user1", 1),
			expected: 0,
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			assert.Equal(t, test.expected, test.id1.Compare(test.id2))
		})
	}
}

func TestID_Equal(t *testing.T) {
	tests := []struct {
		name     string
		id1      ID
		id2      ID
		expected bool
	}{
		{
			name:     "같은 ID인 경우",
			id1:      New("user1", 1),
			id2:      New("user1", 1),
			expected: true,
		},
		{
			name:     "Actor만 다른 경우",
			id1:      New("user1", 1),
			id2:      New("user2", 1),
			expected: false,
		},
		{
			name:     "clock만 다른 경우",
			id1:      New("user1", 1),
			id2:      New("user1", 2),
			expected: false,
		},
		{
			name:     "둘 다 다른 경우",
			id1:      New("user1", 1),
			id2:      New("user2", 2),
			expected: false,
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			assert.Equal(t, test.expected, test.id1.Equal(test.id2))
		})
	}
}

func TestID_String(t *testing.T) {
	tests := []struct {
		name     string
		id       ID
		expected string
	}{
		{
			name:     "ID 문자열 표현 테스트를 구현하세요",
			id:       New("user1", 1),
			expected: "user1:1",
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			assert.Equal(t, test.expected, test.id.String())
		})
	}
}
