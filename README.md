# dsa-go

Implementations of classic data structures and algorithms in Go, written for clarity and backed by tests.
Each structure and algorithm lives in its own self-contained package.

Based on [Data Structures and Algorithms: Annotated Reference with Examples](https://mta.ca/~rrosebru/oldcourse/263114/Dsa.pdf)
by Granville Barnett & Luca Del Tongo.

---

## Data Structures

| Structure | Operations |
|---|---|
| Linked List | Insert, Delete, Search, Traverse, Reverse Traversal |
| Binary Search Tree | Insert, Delete, Search, FindMin/Max, Inorder, Preorder, Postorder, BFS, DFS |
| Heap | Insert, Delete, Search, Traversal |
| Set | Insert (Ordered & Unordered) |
| Queue | Standard, Priority, Double Ended |
| AVL Tree | Insert, Delete, Rotations, Rebalancing |

## Algorithms

| Category | Algorithms |
|---|---|
| Sorting | Bubble Sort, Merge Sort, Quick Sort, Insertion Sort, Shell Sort, Radix Sort |
| Searching | Sequential Search, Probability Search |
| Numeric | Primality Test, Base Conversion, GCD, Max value for N digits, Factorial |
| Strings | Reverse Words, Palindrome Detection, Word Count, Repeated Words, First Matching Character |

---

---

## Running Tests

Each package is a standalone Go module. To test a specific one:

```bash
cd bst
go mod init bst
go test ./... -v
```

Same pattern for any package:

```bash
cd linkedlist && go mod init linkedlist && go test ./... -v
cd heap       && go mod init heap       && go test ./... -v
cd set        && go mod init set        && go test ./... -v
cd queue      && go mod init queue      && go test ./... -v
cd avl        && go mod init avl        && go test ./... -v
cd sorting    && go mod init sorting    && go test ./... -v
cd searching  && go mod init searching  && go test ./... -v
cd numeric    && go mod init numeric    && go test ./... -v
cd strings    && go mod init strings    && go test ./... -v
```

> `go mod init` is a one-time setup per package. Once the `go.mod` file exists, just run `go test ./... -v` on repeat runs.

---

## Complexity Reference

### Data Structures

| Structure | Access | Search | Insert | Delete |
|---|---|---|---|---|
| Linked List | O(n) | O(n) | O(1) | O(n) |
| BST (avg) | O(log n) | O(log n) | O(log n) | O(log n) |
| BST (worst) | O(n) | O(n) | O(n) | O(n) |
| Heap | O(1) top | O(n) | O(log n) | O(log n) |
| AVL Tree | O(log n) | O(log n) | O(log n) | O(log n) |
| Queue | O(1) | O(n) | O(1) | O(1) |

### Sorting Algorithms

| Algorithm | Best | Average | Worst | Space |
|---|---|---|---|---|
| Bubble Sort | O(n) | O(n²) | O(n²) | O(1) |
| Insertion Sort | O(n) | O(n²) | O(n²) | O(1) |
| Shell Sort | O(n log n) | O(n log n) | O(n²) | O(1) |
| Merge Sort | O(n log n) | O(n log n) | O(n log n) | O(n) |
| Quick Sort | O(n log n) | O(n log n) | O(n²) | O(log n) |
| Radix Sort | O(nk) | O(nk) | O(nk) | O(n+k) |

---

## License

MIT