package bst

type Node struct {
	Val   int
	Left  *Node
	Right *Node
}

type BST struct {
	Root *Node
}

func (b *BST) Insert(val int) {
	node := &Node{Val: val}

	if b.Root == nil {
		b.Root = node
		return
	}

	curr := b.Root
	for {
		// less, insert on the left
		if val < curr.Val {
			if curr.Left == nil {
				curr.Left = node
				return
			}
			curr = curr.Left
		} else {
			if curr.Right == nil {
				curr.Right = node
				return
			}
			curr = curr.Right
		}
	}
}

func (b *BST) Search(val int) *Node {
	if b.Root == nil {
		return nil
	}

	curr := b.Root
	for curr != nil {
		if val == curr.Val {
			return curr
		} else if val < curr.Val {
			curr = curr.Left
		} else {
			curr = curr.Right
		}
	}

	return nil
}

func (b *BST) FindMin() *Node {
	if b.Root == nil {
		return nil
	}

	curr := b.Root

	for curr.Left != nil {
		curr = curr.Left
	}

	return curr
}

func (b *BST) FindMax() *Node {
	if b.Root == nil {
		return nil
	}

	curr := b.Root

	for curr.Right != nil {
		curr = curr.Right
	}

	return curr
}

func (b *BST) DeleteVal(val int) {
	b.Root = deleteNode(b.Root, val)
}

func deleteNode(node *Node, val int) *Node {
	if node == nil {
		return nil
	}

	if val < node.Val {
		node.Left = deleteNode(node.Left, val)
	} else if val > node.Val {
		node.Right = deleteNode(node.Right, val)
	} else {
		// node to be deleted found

		// node has 0 or 1 childs
		if node.Left == nil {
			return node.Right
		} else if node.Right == nil {
			return node.Left
		}

		// node has 2 childs
		successor := node.Right
		for successor.Left != nil {
			successor = successor.Left
		}

		node.Val = successor.Val
		node.Right = deleteNode(node.Right, successor.Val)
	}

	return node
}

// Traversals
// Inorder: ascending sorted order {Left -> Node -> Right}
func (b *BST) Inorder() []int {
	result := []int{}
	collectInorder(b.Root, &result)
	return result
}
func collectInorder(n *Node, result *[]int) {
	if n == nil {
		return
	}
	collectInorder(n.Left, result)
	*result = append(*result, n.Val)
	collectInorder(n.Right, result)
}

func (b *BST) Preorder() []int {
	result := []int{}
	collectPreorder(b.Root, &result)
	return result
}
func collectPreorder(n *Node, result *[]int) {
	if n == nil {
		return
	}
	*result = append(*result, n.Val)
	collectPreorder(n.Left, result)
	collectPreorder(n.Right, result)
}

func (b *BST) Postorder() []int {
	result := []int{}
	collectPostorder(b.Root, &result)
	return result
}
func collectPostorder(n *Node, result *[]int) {
	if n == nil {
		return
	}
	collectPostorder(n.Left, result)
	collectPostorder(n.Right, result)
	*result = append(*result, n.Val)
}

func (b *BST) BreadthFirst() []int {
	result := []int{}
	if b.Root == nil {
		return result
	}
	queue := []*Node{b.Root}
	for len(queue) > 0 {
		curr := queue[0]
		queue = queue[1:]
		result = append(result, curr.Val)
		if curr.Left != nil {
			queue = append(queue, curr.Left)
		}
		if curr.Right != nil {
			queue = append(queue, curr.Right)
		}
	}
	return result
}
