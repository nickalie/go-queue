package queue

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestTypedQueueDefaultBackend(t *testing.T) {
	Use(NewChannelBackend())

	q := New[string](randString(10))

	value := randString(20)
	assert.Nil(t, q.Put(value))

	got, err := q.Get()
	assert.Nil(t, err)
	assert.Equal(t, value, got)
}

func TestTypedQueueWithBackend(t *testing.T) {
	q := NewWithBackend[testUser](NewChannelBackend(), randString(10))

	value := randUser()
	assert.Nil(t, q.Put(value))

	got, err := q.Get()
	assert.Nil(t, err)
	assert.Nil(t, equalUsers(value, got))
}

func TestTypedQueueRemove(t *testing.T) {
	q := NewWithBackend[int](NewChannelBackend(), randString(10))
	assert.Nil(t, q.Put(42))
	assert.Nil(t, q.Remove())
}
