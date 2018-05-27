package gods

type Stack interface {
	Push(interface{}) bool
	Pop() interface{}
	Peek() interface{}
	Length() int
}

type fixedStack struct {
	top     int
	maxLen  int
	members []interface{}
}

/* Implementing Static Stacks from here */
func NewFixedStack(maxLen int) *fixedStack {
	fs := new(fixedStack)
	fs.top = -1
	fs.members = make([]interface{}, maxLen, maxLen)
	fs.maxLen = maxLen
	return fs
}

func (st *fixedStack) Push(data interface{}) bool {
	if (st.top + 1) == st.maxLen {
		return false
	}
	st.top = st.top + 1
	st.members[st.top] = data
	return true
}

func (st *fixedStack) Pop() interface{} {
	if st.top < 0 {
		return nil
	}
	d := st.members[st.top]
	st.top = st.top - 1
	return d
}

func (st *fixedStack) Peek() interface{} {
	if st.top < 0 {
		return nil
	}
	return st.members[st.top]
}

func (st *fixedStack) Length() int {
	return st.top + 1
}

/* Implementing Dynamic Stack from here */
type dynamicStackNode struct {
	next   *dynamicStackNode
	member interface{}
}

type dynamicStack struct {
	top  *dynamicStackNode
	slen int
}

func NewDynamicStack() *dynamicStack {
	ds := new(dynamicStack)
	return ds
}

func (st *dynamicStack) Push(data interface{}) bool {
	d := new(dynamicStackNode)
	d.next = st.top
	d.member = data
	st.top = d
	return true
}

func (st *dynamicStack) Pop() interface{} {
	if st.top != nil {
		d := st.top
		st.top = st.top.next
		return d.member
	}
	return nil
}

func (st *dynamicStack) Peek() interface{} {
	if st.top != nil {
		return st.top.member
	}
	return nil
}

func (st *dynamicStack) Length() int {
	return st.slen
}
