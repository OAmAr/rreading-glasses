package internal

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func TestAccumulateEdges(t *testing.T) {
	buf := &edgebuf{}
	assert.Equal(t, 0, buf.len())

	producer := make(chan edge)
	consumer := accumulate(producer, buf)

	producer <- edge{kind: authorEdge, parentID: 100, childIDs: newSet(int64(1))}
	producer <- edge{kind: authorEdge, parentID: 100, childIDs: newSet(int64(2), int64(3))}
	producer <- edge{kind: workEdge, parentID: 100, childIDs: newSet(int64(4))}
	// We unblock as soon as a value is sent down the producer channel but
	// before the buffer is updated. Sleep to allow the other goroutine to allow it
	// to actually push the value into the buffer. Racy but it works for now.
	time.Sleep(10 * time.Millisecond)
	assert.Equal(t, 4, buf.len())

	e := <-consumer
	assert.Equal(t, edge{kind: authorEdge, parentID: 100, childIDs: newSet(int64(1), int64(2), int64(3))}, e)
	time.Sleep(10 * time.Millisecond)
	assert.Equal(t, 1, buf.len())

	e = <-consumer
	assert.Equal(t, edge{kind: workEdge, parentID: 100, childIDs: newSet(int64(4))}, e)
	time.Sleep(10 * time.Millisecond)
	assert.Equal(t, 0, buf.len())

	producer <- edge{kind: authorEdge, parentID: 100, childIDs: newSet(int64(5), int64(6))}
	producer <- edge{kind: authorEdge, parentID: 200, childIDs: newSet(int64(7))}
	producer <- edge{kind: authorEdge, parentID: 100, childIDs: newSet(int64(8))}
	producer <- edge{kind: authorEdge, parentID: 300, childIDs: newSet(int64(9))}
	time.Sleep(10 * time.Millisecond)
	assert.Equal(t, 5, buf.len())

	e = <-consumer
	assert.Equal(t, edge{kind: authorEdge, parentID: 100, childIDs: newSet(int64(5), int64(6), int64(8))}, e)
	time.Sleep(10 * time.Millisecond)
	assert.Equal(t, 2, buf.len())

	e = <-consumer
	assert.Equal(t, edge{kind: authorEdge, parentID: 200, childIDs: newSet(int64(7))}, e)
	time.Sleep(10 * time.Millisecond)
	assert.Equal(t, 1, buf.len())

	e = <-consumer
	assert.Equal(t, edge{kind: authorEdge, parentID: 300, childIDs: newSet(int64(9))}, e)
	time.Sleep(10 * time.Millisecond)
	assert.Equal(t, 0, buf.len())

	close(producer)

	_, ok := <-consumer
	assert.False(t, ok)
}

func TestAccumulateSlice(t *testing.T) {
	buf := slicebuffer[int]{}
	producer := make(chan int)
	consumer := accumulate(producer, &buf)

	// Test this case where we consume before producing.
	go func() {
		time.Sleep(time.Second)
		producer <- -1
	}()
	x := <-consumer
	assert.Equal(t, -1, x)

	producer <- 1
	producer <- 2
	producer <- 3

	n := <-consumer
	assert.Equal(t, 1, n)
	n = <-consumer
	assert.Equal(t, 2, n)
	n = <-consumer
	assert.Equal(t, 3, n)

	close(producer)

	_, ok := <-consumer
	assert.False(t, ok)
}

func TestEdgebufPending(t *testing.T) {
	// pending counts queued plus in-progress children: popping an edge doesn't
	// lower it, only marking it done does, and every change is reported.
	var seen []int
	buf := &edgebuf{onPending: func(n int) { seen = append(seen, n) }}

	buf.push(edge{kind: workEdge, parentID: 1, childIDs: newSet(int64(10))})
	buf.push(edge{kind: workEdge, parentID: 1, childIDs: newSet(int64(10), int64(11))}) // merged, adds 1
	buf.push(edge{kind: refreshDone, parentID: 2})                                      // no children
	assert.Equal(t, 2, buf.pendingLen())

	e := buf.pop()
	assert.Equal(t, 0, buf.len(), "popped edge has left the queue")
	assert.Equal(t, 2, buf.pendingLen(), "but is still being worked on")

	buf.done(e)
	assert.Equal(t, 0, buf.pendingLen())

	buf.done(buf.pop()) // the refreshDone edge
	assert.Equal(t, 0, buf.pendingLen())
	assert.Equal(t, []int{1, 2, 0}, seen)
}
