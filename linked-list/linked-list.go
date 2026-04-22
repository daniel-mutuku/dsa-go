package linkedlist

type Node struct {
	Value int
	Next  *Node
}

type LinkedList struct {
	Head *Node
}

func (l *LinkedList) AddAtBeginning(val int) {
	if l == nil {
		return
	}

	// empty list
	if l.Head == nil {
		l.Head = &Node{Value: val}
		return
	}

	currHead := l.Head
	l.Head = &Node{Value: val, Next: currHead}
}

func (l *LinkedList) AddAtEnd(val int) {
	if l == nil {
		return
	}

	// empty list
	if l.Head == nil {
		l.Head = &Node{Value: val}
		return
	}

	// traverse the list to append at the end
	n := l.Head
	for n.Next != nil {
		n = n.Next
	}

	n.Next = &Node{Value: val}
}

func (l *LinkedList) AddAtIndex(val int, pos int) {
	if l == nil || pos < 0 {
		return
	}

	// if position == 0
	if pos == 0 {
		l.AddAtBeginning(val)
		return
	}

	idx := 0
	n := l.Head
	for n.Next != nil {
		if idx == (pos - 1) {
			n.Next = &Node{Value: val, Next: n.Next}
			break
		}

		n = n.Next
		idx++
	}

}

func (l *LinkedList) DeleteFromBeginning() {
	if l == nil || l.Head == nil {
		return
	}

	l.Head = l.Head.Next
}

func (l *LinkedList) DeleteFromEnd() {
	if l.Head == nil {
		return
	}

	// single item list
	if l.Head.Next == nil {
		l.Head = nil
		return
	}

	n := l.Head
	prev := n
	for n != nil {
		if n.Next == nil {
			prev.Next = nil
			break
		}
		prev = n
		n = n.Next
	}
}

func (l *LinkedList) DeleteByValue(val int) {
	if l.Head == nil {
		return
	}

	// head is the target
	if l.Head.Value == val {
		l.Head = l.Head.Next
		return
	}

	prev := l.Head
	n := l.Head.Next
	for n != nil {
		if n.Value == val {
			prev.Next = n.Next
			return
		}
		prev = n
		n = n.Next
	}
}

func (l *LinkedList) SearchByValue(val int) *Node {
	if l.Head == nil {
		return nil
	}

	n := l.Head
	for n != nil {
		if n.Value == val {
			return n
		}
		n = n.Next
	}

	return nil
}

func (l *LinkedList) ToSlice() []int {
	if l.Head == nil {
		return nil
	}

	var listValues []int
	n := l.Head
	for n != nil {
		listValues = append(listValues, n.Value)
		n = n.Next
	}

	return listValues
}

func (l *LinkedList) Reverse() {
	if l.Head == nil {
		return
	}

	curr := l.Head
	var prev *Node

	for curr != nil {
		next := curr.Next
		curr.Next = prev
		prev = curr
		curr = next
	}

	l.Head = prev
}
