/*
Package queue provides a fast, ring-buffer queue based on the version suggested by Dariusz Górecki.
Using this instead of other, simpler, queue implementations (slice+append or linked list) provides
substantial memory and time benefits, and fewer GC pauses.

The queue implemented here is as fast as it is for an additional reason: it is *not* thread-safe.
*/
package queue

// minQueueLen is smallest capacity that queue may have.
// Must be power of 2 for bitwise modulus: x % n == x & (n - 1).
const minQueueLen = 16

// Queue represents a single instance of the queue data structure.
type Queue struct {
	buf               []interface{}
	head, tail, count int
}

// New constructs and returns a new Queue.
func New() *Queue { _ = "STUB: not implemented"; return nil }

// Length returns the number of elements currently stored in the queue.
func (q *Queue) Length() int {
	_ = "STUB: not implemented"

	// resizes the queue to fit exactly twice its current contents
	// this can result in shrinking if the queue is less than half-full
	return 0
}

func (q *Queue) resize() { _ = "STUB: not implemented"; return }

// Add puts an element on the end of the queue.
func (q *Queue) Add(elem interface{}) { _ = "STUB: not implemented"; return }

// bitwise modulus

// Peek returns the element at the head of the queue. This call panics
// if the queue is empty.
func (q *Queue) Peek() interface{} { _ = "STUB: not implemented"; return nil }

// Get returns the element at index i in the queue. If the index is
// invalid, the call will panic. This method accepts both positive and
// negative index values. Index 0 refers to the first element, and
// index -1 refers to the last.
func (q *Queue) Get(i int) interface{} {
	_ = "STUB: not implemented"
	// If indexing backwards, convert to positive index.
	return nil
}

// bitwise modulus

// Remove removes and returns the element from the front of the queue. If the
// queue is empty, the call will panic.
func (q *Queue) Remove() interface{} { _ = "STUB: not implemented"; return nil }

// bitwise modulus

// Resize down if buffer 1/4 full.
