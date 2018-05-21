package gods

import "fmt"

const (
	DynamicQueue = 1
	FixedQueue   = 2
)

type Queue interface {
	enqueue(interface{}) bool
	dequeue() interface{}
	peek() interface{}
	length() int
}

type fixedQ struct {
	front   int
	back    int
	qlen    int
	maxLen  int
	members []interface{}
}

func NewFixedQueue(maxLen int) Queue {
	q := new(fixedQ)
	q.members = make([]interface{}, maxLen, maxLen)
	q.front = 0
	q.maxLen = maxLen
	return q
}

func (fq *fixedQ) enqueue(data interface{}) bool {

	if fq.qlen == fq.maxLen {
		return false
	}

	fq.members[fq.back] = data
	fq.back++
	fq.qlen++
	return true
}

func (fq *fixedQ) dequeue() (data interface{}) {

	if fq.qlen == 0 {
		return nil
	}
	data = fq.members[fq.front]
	fq.front++
	fq.qlen--

	if fq.qlen == 0 {
		fq.front = 0
		fq.back = 0
	}
	return
}

func (fq *fixedQ) length() int {
	return fq.maxLen
}

func (fq *fixedQ) peek() interface{} {
	if fq.qlen > 0 {
		return fq.members[fq.front]
	}
	return nil
}

type dynamicQNode struct {
	next *dynamicQNode
	data interface{}
}

type dynamicQ struct {
	qlen  int
	front *dynamicQNode
	tail  *dynamicQNode
}

func NewDynamicQueue() Queue {
	q := new(dynamicQ)
	return q
}

func (dq *dynamicQ) enqueue(data interface{}) bool {
	var dqn *dynamicQNode

	dqn = new(dynamicQNode)
	dqn.next = nil
	dqn.data = data

	if dq.front == nil {
		dq.front = dqn
		dq.tail = dqn
	} else {
		dq.tail.next = dqn
		dq.tail = dqn
	}
	dq.qlen++
	return true
}

func (dq *dynamicQ) dequeue() interface{} {

	if dq.front != nil {
		dqn := dq.front
		dq.front = dqn.next
		if dqn == dq.tail {
			dq.tail = dqn.next
		}
		dq.qlen--
		return dqn.data
	} else {
		panic(fmt.Sprintf("Dequeuing from an empty Q, Current Q Length %d", dq.qlen))
	}

	return nil
}

func (dq *dynamicQ) length() int {
	return dq.qlen
}

func (dq *dynamicQ) peek() interface{} {
	if dq.front != nil {
		return dq.front.data
	}
	return nil
}
