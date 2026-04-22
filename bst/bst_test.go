package bst

import (
	"reflect"
	"testing"
)

// helper: builds a BST from a slice of values
func buildBST(vals []int) *BST {
	b := &BST{}
	for _, v := range vals {
		b.Insert(v)
	}
	return b
}

// INSERT
func TestInsert_EmptyTree(t *testing.T) {
	b := &BST{}
	b.Insert(5)

	if b.Root == nil {
		t.Fatal("expected root to be set, got nil")
	}
	if b.Root.Val != 5 {
		t.Errorf("expected root val 5, got %d", b.Root.Val)
	}
}

func TestInsert_LeftAndRight(t *testing.T) {
	b := buildBST([]int{5, 3, 7})

	if b.Root.Left.Val != 3 {
		t.Errorf("expected left child 3, got %d", b.Root.Left.Val)
	}
	if b.Root.Right.Val != 7 {
		t.Errorf("expected right child 7, got %d", b.Root.Right.Val)
	}
}

func TestInsert_Duplicate(t *testing.T) {
	// duplicates go right — just ensure no crash and tree is valid
	b := buildBST([]int{5, 5})

	if b.Root.Right.Val != 5 {
		t.Errorf("expected duplicate to go right, got %d", b.Root.Right.Val)
	}
}

func TestInsert_SortedInput_SkewedTree(t *testing.T) {
	// worst case: sorted input produces a right-skewed tree
	b := buildBST([]int{1, 2, 3, 4, 5})

	curr := b.Root
	for i := 1; i <= 5; i++ {
		if curr == nil || curr.Val != i {
			t.Fatalf("expected node %d, got nil or wrong val", i)
		}
		curr = curr.Right
	}
}

// SEARCH
func TestSearch_Found(t *testing.T) {
	b := buildBST([]int{5, 3, 7, 1, 4})

	node := b.Search(4)
	if node == nil {
		t.Fatal("expected to find 4, got nil")
	}
	if node.Val != 4 {
		t.Errorf("expected val 4, got %d", node.Val)
	}
}

func TestSearch_NotFound(t *testing.T) {
	b := buildBST([]int{5, 3, 7})

	node := b.Search(99)
	if node != nil {
		t.Errorf("expected nil for missing value, got %d", node.Val)
	}
}

func TestSearch_EmptyTree(t *testing.T) {
	b := &BST{}
	node := b.Search(5)
	if node != nil {
		t.Error("expected nil on empty tree search")
	}
}

func TestSearch_Root(t *testing.T) {
	b := buildBST([]int{5, 3, 7})
	node := b.Search(5)
	if node == nil || node.Val != 5 {
		t.Error("expected to find root value 5")
	}
}

// FIND MIN / MAX
func TestFindMin(t *testing.T) {
	b := buildBST([]int{5, 3, 7, 1, 4})
	min := b.FindMin()
	if min == nil || min.Val != 1 {
		t.Errorf("expected min 1, got %v", min)
	}
}

func TestFindMax(t *testing.T) {
	b := buildBST([]int{5, 3, 7, 1, 4})
	max := b.FindMax()
	if max == nil || max.Val != 7 {
		t.Errorf("expected max 7, got %v", max)
	}
}

func TestFindMin_EmptyTree(t *testing.T) {
	b := &BST{}
	if b.FindMin() != nil {
		t.Error("expected nil for FindMin on empty tree")
	}
}

func TestFindMax_EmptyTree(t *testing.T) {
	b := &BST{}
	if b.FindMax() != nil {
		t.Error("expected nil for FindMax on empty tree")
	}
}

func TestFindMin_SingleNode(t *testing.T) {
	b := buildBST([]int{42})
	if b.FindMin().Val != 42 {
		t.Error("expected min to be 42 on single node tree")
	}
}

// DELETE
func TestDelete_LeafNode(t *testing.T) {
	b := buildBST([]int{5, 3, 7})
	b.DeleteVal(3)

	if b.Root.Left != nil {
		t.Errorf("expected left child to be nil after deleting leaf 3")
	}
}

func TestDelete_OneChild(t *testing.T) {
	b := buildBST([]int{5, 3, 7, 1})
	// 3 has only a left child (1)
	b.DeleteVal(3)

	if b.Root.Left.Val != 1 {
		t.Errorf("expected 1 to replace 3, got %d", b.Root.Left.Val)
	}
}

func TestDelete_TwoChildren(t *testing.T) {
	b := buildBST([]int{5, 3, 7, 1, 4})
	// 3 has two children: 1 and 4
	// inorder successor of 3 is 4
	b.DeleteVal(3)

	if b.Root.Left.Val != 4 {
		t.Errorf("expected inorder successor 4 to replace 3, got %d", b.Root.Left.Val)
	}
}

func TestDelete_Root(t *testing.T) {
	b := buildBST([]int{5, 3, 7})
	b.DeleteVal(5)

	// inorder successor of 5 is 7
	if b.Root.Val != 7 {
		t.Errorf("expected new root to be 7, got %d", b.Root.Val)
	}
}

func TestDelete_NonExistent(t *testing.T) {
	b := buildBST([]int{5, 3, 7})
	// should not panic or change tree
	b.DeleteVal(99)

	if b.Root.Val != 5 || b.Root.Left.Val != 3 || b.Root.Right.Val != 7 {
		t.Error("tree should be unchanged after deleting non-existent value")
	}
}

func TestDelete_EmptyTree(t *testing.T) {
	b := &BST{}
	// should not panic
	b.DeleteVal(5)
}

// TRAVERSALS

//         5
//        / \
//       3   7
//      / \
//     1   4

func TestInorder(t *testing.T) {
	b := buildBST([]int{5, 3, 7, 1, 4})
	got := b.Inorder()
	want := []int{1, 3, 4, 5, 7} // always ascending in a BST
	if !reflect.DeepEqual(got, want) {
		t.Errorf("Inorder: got %v, want %v", got, want)
	}
}

func TestPreorder(t *testing.T) {
	b := buildBST([]int{5, 3, 7, 1, 4})
	got := b.Preorder()
	want := []int{5, 3, 1, 4, 7}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("Preorder: got %v, want %v", got, want)
	}
}

func TestPostorder(t *testing.T) {
	b := buildBST([]int{5, 3, 7, 1, 4})
	got := b.Postorder()
	want := []int{1, 4, 3, 7, 5}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("Postorder: got %v, want %v", got, want)
	}
}

func TestBreadthFirst(t *testing.T) {
	b := buildBST([]int{5, 3, 7, 1, 4})
	got := b.BreadthFirst()
	want := []int{5, 3, 7, 1, 4}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("BreadthFirst: got %v, want %v", got, want)
	}
}

func TestTraversals_EmptyTree(t *testing.T) {
	b := &BST{}
	if len(b.Inorder()) != 0 {
		t.Error("Inorder on empty tree should return empty slice")
	}
	if len(b.Preorder()) != 0 {
		t.Error("Preorder on empty tree should return empty slice")
	}
	if len(b.Postorder()) != 0 {
		t.Error("Postorder on empty tree should return empty slice")
	}
	if len(b.BreadthFirst()) != 0 {
		t.Error("BreadthFirst on empty tree should return empty slice")
	}
}

func TestInorder_IsSorted(t *testing.T) {
	// property test: inorder of any BST must always be sorted
	b := buildBST([]int{10, 2, 8, 15, 3, 7, 20, 1})
	got := b.Inorder()
	for i := 1; i < len(got); i++ {
		if got[i] < got[i-1] {
			t.Errorf("Inorder not sorted at index %d: %v", i, got)
		}
	}
}
