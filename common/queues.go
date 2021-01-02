package common

type Queue interface {
	Enqueue(interface{}) bool
	Dequeue() interface{}
	Peek() interface{}
	Length() int
}

type fixedQ struct {
	front   int
	back    int
	qlen    int
	maxLen  int
	members []interface{}
}

func NewQueue(maxLen int) Queue {
	if maxLen > 0 {
		return NewFixedQueue(maxLen)
	} else {
		return NewDynamicQueue()
	}
}

func NewFixedQueue(maxLen int) Queue {
	q := new(fixedQ)
	q.members = make([]interface{}, maxLen, maxLen)
	q.front = 0
	q.maxLen = maxLen
	return q
}

func (fq *fixedQ) Enqueue(data interface{}) bool {

	if fq.qlen == fq.maxLen {
		return false
	}

	fq.members[fq.back] = data
	fq.back++
	fq.qlen++
	return true
}

func (fq *fixedQ) Dequeue() (data interface{}) {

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

func (fq *fixedQ) Length() int {
	return fq.qlen
}

func (fq *fixedQ) Peek() interface{} {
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

func (dq *dynamicQ) Enqueue(data interface{}) bool {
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

func (dq *dynamicQ) Dequeue() interface{} {

	if dq.front == nil {
		return nil
	}
	dqn := dq.front
	dq.front = dqn.next
	if dqn == dq.tail {
		dq.tail = dqn.next
	}
	dq.qlen--
	return dqn.data

}

func (dq *dynamicQ) Length() int {
	return dq.qlen
}

func (dq *dynamicQ) Peek() interface{} {
	if dq.front != nil {
		return dq.front.data
	}
	return nil
}
