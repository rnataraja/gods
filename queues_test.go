package gods

import (
	"fmt"
	"testing"
)

func TestFixedQueue(t *testing.T) {

	a := []int{1, 2, 3, 4, 5, 6, 7}

	fmt.Printf("Now Testing Fixed Queues\n")

	q := NewFixedQueue(5)

	for _, v := range a {
		q.Enqueue(v)
		i := q.Peek()
		if i.(int) != 1 {
			fmt.Printf("Front of the Queue not correct")
		}
	}
	fmt.Printf("Enqueue done: Length of the queue is %d\n", q.Length())

	fmt.Printf("Now Dequeuing\n")
	for e := q.Dequeue(); e != nil; e = q.Dequeue() {
		fmt.Printf("Dequeued Value is %d\n", e.(int))
	}
	fmt.Printf("Length of the queue is %d\n", q.Length())
	fmt.Printf("Finished testing Fixed queues\n")
}

func TestDynamicQueue(t *testing.T) {

	fmt.Printf("Now Testing Dynamic Queues\n")
	q := NewDynamicQueue()

	a := []int{1, 2, 3, 4, 5, 6, 7}

	for _, v := range a {
		q.Enqueue(v)
		i := q.Peek()
		if i.(int) != 1 {
			fmt.Printf("Front of the Queue not correct")
		}
	}
	fmt.Printf("Enqueue Done: Length of the queue is %d\n", q.Length())

	fmt.Printf("Now Dequeuing\n")
	for e := q.Dequeue(); e != nil; e = q.Dequeue() {
		fmt.Printf("Dequeued Value is %d\n", e.(int))
	}
	fmt.Printf("Length of the queue is %d\n", q.Length())
	fmt.Printf("Finished testing Dynamic Queues\n")
}
