package linkedlist

import (
	"reflect"
	"testing"
)

// helper: build a linked list from a slice
func fromSlice(vals []int) *LinkedList {
	l := &LinkedList{}
	for _, v := range vals {
		l.AddAtEnd(v)
	}
	return l
}

// AddAtBeginning 
func TestAddAtBeginning(t *testing.T) {
	tests := []struct {
		name   string
		input  []int 
		expect []int
	}{
		{"empty list", []int{1}, []int{1}},
		{"single prepend", []int{1, 2}, []int{2, 1}},
		{"multiple prepends", []int{1, 2, 3}, []int{3, 2, 1}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			l := &LinkedList{}
			for _, v := range tt.input {
				l.AddAtBeginning(v)
			}
			assertList(t, l, tt.expect)
		})
	}
}

// AddAtEnd 
func TestAddAtEnd(t *testing.T) {
	tests := []struct {
		name   string
		input  []int
		expect []int
	}{
		{"empty list", []int{1}, []int{1}},
		{"multiple appends", []int{1, 2, 3}, []int{1, 2, 3}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			l := &LinkedList{}
			for _, v := range tt.input {
				l.AddAtEnd(v)
			}
			assertList(t, l, tt.expect)
		})
	}
}

// AddAtIndex 
func TestAddAtIndex(t *testing.T) {
	tests := []struct {
		name   string
		start  []int
		val    int
		pos    int
		expect []int
	}{
		{"insert at 0 (head)", []int{1, 2, 3}, 0, 0, []int{0, 1, 2, 3}},
		{"insert in middle", []int{1, 2, 3}, 99, 1, []int{1, 99, 2, 3}},
		{"insert near end", []int{1, 2, 3}, 99, 2, []int{1, 2, 99, 3}},
		{"negative index is no-op", []int{1, 2, 3}, 99, -1, []int{1, 2, 3}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			l := fromSlice(tt.start)
			l.AddAtIndex(tt.val, tt.pos)
			assertList(t, l, tt.expect)
		})
	}
}

// DeleteFromBeginning 
func TestDeleteFromBeginning(t *testing.T) {
	tests := []struct {
		name   string
		start  []int
		expect []int
	}{
		{"single element becomes empty", []int{1}, nil},
		{"removes head", []int{1, 2, 3}, []int{2, 3}},
		{"empty list is no-op", []int{}, nil},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			l := fromSlice(tt.start)
			l.DeleteFromBeginning()
			assertList(t, l, tt.expect)
		})
	}
}

// DeleteFromEnd
func TestDeleteFromEnd(t *testing.T) {
	tests := []struct {
		name   string
		start  []int
		expect []int
	}{
		{"single element becomes empty", []int{1}, nil},
		{"removes tail", []int{1, 2, 3}, []int{1, 2}},
		{"empty list is no-op", []int{}, nil},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			l := fromSlice(tt.start)
			l.DeleteFromEnd()
			assertList(t, l, tt.expect)
		})
	}
}

// DeleteByValue 
func TestDeleteByValue(t *testing.T) {
	tests := []struct {
		name   string
		start  []int
		val    int
		expect []int
	}{
		{"delete head", []int{1, 2, 3}, 1, []int{2, 3}},
		{"delete tail", []int{1, 2, 3}, 3, []int{1, 2}},
		{"delete middle", []int{1, 2, 3}, 2, []int{1, 3}},
		{"value not found is no-op", []int{1, 2, 3}, 99, []int{1, 2, 3}},
		{"empty list is no-op", []int{}, 1, nil},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			l := fromSlice(tt.start)
			l.DeleteByValue(tt.val)
			assertList(t, l, tt.expect)
		})
	}
}

// SearchByValue 
func TestSearchByValue(t *testing.T) {
	l := fromSlice([]int{10, 20, 30})

	t.Run("found", func(t *testing.T) {
		node := l.SearchByValue(20)
		if node == nil {
			t.Fatal("expected node, got nil")
		}
		if node.Value != 20 {
			t.Errorf("got value %d, want 20", node.Value)
		}
	})

	t.Run("not found returns nil", func(t *testing.T) {
		if node := l.SearchByValue(99); node != nil {
			t.Errorf("expected nil, got node with value %d", node.Value)
		}
	})

	t.Run("empty list returns nil", func(t *testing.T) {
		empty := &LinkedList{}
		if node := empty.SearchByValue(1); node != nil {
			t.Errorf("expected nil, got node with value %d", node.Value)
		}
	})
}

// Reverse 
func TestReverse(t *testing.T) {
	tests := []struct {
		name   string
		start  []int
		expect []int
	}{
		{"empty list", []int{}, nil},
		{"single element", []int{1}, []int{1}},
		{"two elements", []int{1, 2}, []int{2, 1}},
		{"multiple elements", []int{1, 2, 3, 4, 5}, []int{5, 4, 3, 2, 1}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			l := fromSlice(tt.start)
			l.Reverse()
			assertList(t, l, tt.expect)
		})
	}
}

// ToSlice 
func TestToSlice(t *testing.T) {
	t.Run("empty list returns nil", func(t *testing.T) {
		l := &LinkedList{}
		if got := l.ToSlice(); got != nil {
			t.Errorf("expected nil, got %v", got)
		}
	})

	t.Run("returns correct slice", func(t *testing.T) {
		l := fromSlice([]int{1, 2, 3})
		want := []int{1, 2, 3}
		if got := l.ToSlice(); !reflect.DeepEqual(got, want) {
			t.Errorf("got %v, want %v", got, want)
		}
	})
}

// helper
func assertList(t *testing.T, l *LinkedList, want []int) {
	t.Helper()
	got := l.ToSlice()
	if !reflect.DeepEqual(got, want) {
		t.Errorf("list mismatch\n  got:  %v\n  want: %v", got, want)
	}
}
