package dsa

import (
	"fmt"
	"math"
	"math/big"
	"math/rand"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"testing"

	"github.com/chuma-beep/mathua/internal/generator"
)

// Recompute DSA answers from the parameters printed in each question using
// independent implementations. Proof items are checked by their own tests.

func reInts(t *testing.T, q, pattern string) []int {
	t.Helper()
	m := regexp.MustCompile(pattern).FindStringSubmatch(q)
	if m == nil {
		t.Fatalf("no match for %q in %q", pattern, q)
	}
	out := make([]int, len(m)-1)
	for i := 1; i < len(m); i++ {
		v, err := strconv.Atoi(m[i])
		if err != nil {
			t.Fatalf("bad int %q in %q", m[i], q)
		}
		out[i-1] = v
	}
	return out
}

func refIntList(t *testing.T, q, pattern string) []int {
	t.Helper()
	m := regexp.MustCompile(pattern).FindStringSubmatch(q)
	if m == nil {
		t.Fatalf("no match for %q in %q", pattern, q)
	}
	parts := strings.Split(m[1], ",")
	out := make([]int, len(parts))
	for i, s := range parts {
		v, err := strconv.Atoi(strings.TrimSpace(s))
		if err != nil {
			t.Fatalf("bad int %q in %q", s, q)
		}
		out[i] = v
	}
	return out
}

func refFloorLog2(n int) int {
	k := 0
	for n > 1 {
		n /= 2
		k++
	}
	return k
}

func refCeilLog2(n int) int {
	k, p := 0, 1
	for p < n {
		p *= 2
		k++
	}
	return k
}

func refFactorial(n int) int {
	f := 1
	for i := 2; i <= n; i++ {
		f *= i
	}
	return f
}

func refPow(base, exp int) int {
	out := 1
	for i := 0; i < exp; i++ {
		out *= base
	}
	return out
}

func refCeilDiv(a, b int) int { return (a + b - 1) / b }

func refInsertionSort(a []int, k int) []int {
	out := append([]int(nil), a...)
	for i := 1; i <= k && i < len(out); i++ {
		key := out[i]
		j := i - 1
		for j >= 0 && out[j] > key {
			out[j+1] = out[j]
			j--
		}
		out[j+1] = key
	}
	return out
}

func refMerge(left, right []int) ([]int, int) {
	out := make([]int, 0, len(left)+len(right))
	i, j, comparisons := 0, 0, 0
	for i < len(left) && j < len(right) {
		comparisons++
		if left[i] <= right[j] {
			out = append(out, left[i])
			i++
		} else {
			out = append(out, right[j])
			j++
		}
	}
	out = append(out, left[i:]...)
	out = append(out, right[j:]...)
	return out, comparisons
}

func refLomuto(a []int) ([]int, int) {
	out := append([]int(nil), a...)
	pivot := out[len(out)-1]
	i := -1
	for j := 0; j < len(out)-1; j++ {
		if out[j] <= pivot {
			i++
			out[i], out[j] = out[j], out[i]
		}
	}
	out[i+1], out[len(out)-1] = out[len(out)-1], out[i+1]
	return out, i + 1
}

type refBST struct {
	key         int
	left, right *refBST
}

func refBSTInsert(n *refBST, key int) *refBST {
	if n == nil {
		return &refBST{key: key}
	}
	if key < n.key {
		n.left = refBSTInsert(n.left, key)
	} else {
		n.right = refBSTInsert(n.right, key)
	}
	return n
}

func refBSTBuild(values []int) *refBST {
	var root *refBST
	for _, v := range values {
		root = refBSTInsert(root, v)
	}
	return root
}

func refBSTHeight(n *refBST) int {
	if n == nil {
		return -1
	}
	l, r := refBSTHeight(n.left), refBSTHeight(n.right)
	if l > r {
		return l + 1
	}
	return r + 1
}

func refBSTComparisons(n *refBST, key int) int {
	count := 0
	for n != nil {
		count++
		if key == n.key {
			return count
		}
		if key < n.key {
			n = n.left
		} else {
			n = n.right
		}
	}
	return count
}

func refBSTTwoChild(n *refBST) int {
	if n == nil {
		return 0
	}
	here := 0
	if n.left != nil && n.right != nil {
		here = 1
	}
	return here + refBSTTwoChild(n.left) + refBSTTwoChild(n.right)
}

type refAVL struct {
	key         int
	height      int
	left, right *refAVL
}

func refAVLH(n *refAVL) int {
	if n == nil {
		return -1
	}
	return n.height
}

func refAVLUpdate(n *refAVL) {
	l, r := refAVLH(n.left), refAVLH(n.right)
	if l > r {
		n.height = l + 1
	} else {
		n.height = r + 1
	}
}

func refRotateRight(y *refAVL) *refAVL {
	x := y.left
	y.left = x.right
	x.right = y
	refAVLUpdate(y)
	refAVLUpdate(x)
	return x
}

func refRotateLeft(x *refAVL) *refAVL {
	y := x.right
	x.right = y.left
	y.left = x
	refAVLUpdate(x)
	refAVLUpdate(y)
	return y
}

func refAVLInsert(n *refAVL, key int) *refAVL {
	if n == nil {
		return &refAVL{key: key, height: 0}
	}
	if key < n.key {
		n.left = refAVLInsert(n.left, key)
	} else {
		n.right = refAVLInsert(n.right, key)
	}
	refAVLUpdate(n)
	balance := refAVLH(n.left) - refAVLH(n.right)
	if balance > 1 && key < n.left.key {
		return refRotateRight(n)
	}
	if balance < -1 && key > n.right.key {
		return refRotateLeft(n)
	}
	if balance > 1 && key > n.left.key {
		n.left = refRotateLeft(n.left)
		return refRotateRight(n)
	}
	if balance < -1 && key < n.right.key {
		n.right = refRotateRight(n.right)
		return refRotateLeft(n)
	}
	return n
}

func refAVLBuild(values []int) *refAVL {
	var root *refAVL
	for _, v := range values {
		root = refAVLInsert(root, v)
	}
	return root
}

func refBFS(start int, adj [][]int) []int {
	seen := make([]bool, len(adj))
	seen[start] = true
	queue := []int{start}
	out := make([]int, 0, len(adj))
	for len(queue) > 0 {
		u := queue[0]
		queue = queue[1:]
		out = append(out, u)
		for _, v := range adj[u] {
			if !seen[v] {
				seen[v] = true
				queue = append(queue, v)
			}
		}
	}
	return out
}

func refDFS(start int, adj [][]int) []int {
	seen := make([]bool, len(adj))
	out := make([]int, 0, len(adj))
	var visit func(int)
	visit = func(u int) {
		seen[u] = true
		out = append(out, u)
		for _, v := range adj[u] {
			if !seen[v] {
				visit(v)
			}
		}
	}
	visit(start)
	return out
}

func lettersOf(order []int) string {
	parts := make([]string, len(order))
	for i, v := range order {
		parts[i] = string(rune('A' + v))
	}
	return strings.Join(parts, ",")
}

func joinInts(xs []int) string {
	parts := make([]string, len(xs))
	for i, v := range xs {
		parts[i] = strconv.Itoa(v)
	}
	return strings.Join(parts, ",")
}

func dsGraphFromQuestion(t *testing.T, q string) (start int, adj [][]int, edges [][2]int) {
	t.Helper()
	start = int(regexp.MustCompile(`starts at ([A-Z])`).FindStringSubmatch(q)[1][0] - 'A')
	edgePart := regexp.MustCompile(`edges ([A-Z]-[A-Z](?:, [A-Z]-[A-Z])*)`).FindStringSubmatch(q)[1]
	maxVertex := start
	for _, e := range regexp.MustCompile(`([A-Z])-([A-Z])`).FindAllStringSubmatch(edgePart, -1) {
		a := int(e[1][0] - 'A')
		b := int(e[2][0] - 'A')
		if a > maxVertex {
			maxVertex = a
		}
		if b > maxVertex {
			maxVertex = b
		}
		edges = append(edges, [2]int{a, b})
	}
	adj = make([][]int, maxVertex+1)
	for _, e := range edges {
		adj[e[0]] = append(adj[e[0]], e[1])
		adj[e[1]] = append(adj[e[1]], e[0])
	}
	for i := range adj {
		sort.Ints(adj[i])
	}
	return start, adj, edges
}

func recomputeDSA(t *testing.T, id string, p generator.Problem) string {
	t.Helper()
	q := p.Question
	switch id {
	case "dsa.foundations.cost":
		if m := regexp.MustCompile(`pair 1 <= i < j <= n\. For n = (\d+)`).FindStringSubmatch(q); m != nil {
			n, _ := strconv.Atoi(m[1])
			return strconv.Itoa(n * (n - 1) / 2)
		}
		if m := regexp.MustCompile(`pair 1 <= i <= j <= n\. For n = (\d+)`).FindStringSubmatch(q); m != nil {
			n, _ := strconv.Atoi(m[1])
			return strconv.Itoa(n * (n + 1) / 2)
		}
		if regexp.MustCompile(`counter i = 1, 2, 4, 8, \.\.\. runs while i <= n\. For n = (\d+)`).MatchString(q) {
			n := reInts(t, q, `For n = (\d+)`)[0]
			count := 0
			for i := 1; i <= n; i *= 2 {
				count++
			}
			return strconv.Itoa(count)
		}
		if regexp.MustCompile(`A single loop over n items performs one comparison per item\. For n = (\d+)`).MatchString(q) {
			n := reInts(t, q, `For n = (\d+)`)[0]
			return strconv.Itoa(n)
		}
		if regexp.MustCompile(`first scans n items once, then runs a double loop over all pairs 1 <= i < j <= n\. For n = (\d+)`).MatchString(q) {
			n := reInts(t, q, `For n = (\d+)`)[0]
			return strconv.Itoa(n + n*(n-1)/2)
		}
		if regexp.MustCompile(`For T\(n\) = (\d+) n\^3 \+ (\d+) n\^2, find the smallest integer N`).MatchString(q) {
			m := reInts(t, q, `For T\(n\) = (\d+) n\^3 \+ (\d+) n\^2`)
			return strconv.Itoa(refCeilDiv(m[1], m[0]))
		}
		if regexp.MustCompile(`A loop body costs (\d+) operations and runs n times, while an outer loop over n values adds (\d+) operations per value\. For n = (\d+)`).MatchString(q) {
			m := reInts(t, q, `A loop body costs (\d+) operations and runs n times, while an outer loop over n values adds (\d+) operations per value\. For n = (\d+)`)
			return strconv.Itoa(m[0]*m[2]*m[2] + m[1]*m[2])
		}
		if strings.Contains(q, "A dynamic array starts empty and doubles its capacity whenever it is full. How many element copies occur over n = ") {
			n := reInts(t, q, `over n = (\d+) insertions`)[0]
			return strconv.Itoa(n - 1)
		}
		if strings.Contains(q, "A dynamic array has capacity ") && strings.Contains(q, "is full. The next insertion doubles the capacity and copies every stored element. How many elements are copied by that one insertion?") {
			n := reInts(t, q, `A dynamic array has capacity (\d+) and is full`)[0]
			return strconv.Itoa(n)
		}
		if strings.Contains(q, "a doubling array performs n - 1 element copies in total. What is the amortized number of copies per insertion, rounded to the nearest integer?") {
			n := reInts(t, q, `Over n = (\d+) insertions`)[0]
			val := float64(n-1) / float64(n)
			return strconv.Itoa(int(math.Round(val)))
		}
		if strings.Contains(q, "How many resizes occur before it first holds 2^") {
			k := reInts(t, q, `2\^(\d+) elements`)[0]
			return strconv.Itoa(k)
		}

	case "dsa.foundations.recurrences":
		if m := regexp.MustCompile(`T\(1\) = (\d+) and T\(n\) = T\(n-1\) \+ (\d+)\. Give T\((\d+)\)`).FindStringSubmatch(q); m != nil {
			v := reInts(t, q, `T\(1\) = (\d+) and T\(n\) = T\(n-1\) \+ (\d+)\. Give T\((\d+)\)`)
			return strconv.Itoa(v[0] + v[1]*(v[2]-1))
		}
		if strings.Contains(q, "T(1) = 1 and T(n) = T(n-1) + n.") {
			n := reInts(t, q, `Give T\((\d+)\)`)[0]
			return strconv.Itoa(n * (n + 1) / 2)
		}
		if strings.Contains(q, "and T(n) = T(n-1) + n. Give T(") {
			m := reInts(t, q, `T\(1\) = (\d+) and T\(n\) = T\(n-1\) \+ n\. Give T\((\d+)\)`)
			n := m[1]
			return strconv.Itoa(m[0] + n*(n+1)/2 - 1)
		}
		if strings.Contains(q, "use the master theorem to give the exponent p") {
			m := reInts(t, q, `For T\(n\) = (\d+) T\(n/(\d+)\) \+ n\^(\d+)`)
			a, b, d := m[0], m[1], m[2]
			logPart := 0
			for p := 1; p < a; p *= b {
				logPart++
			}
			exponent := d
			if logPart > exponent {
				exponent = logPart
			}
			return strconv.Itoa(exponent)
		}
		if strings.Contains(q, "T(n) = 2T(n/2) + n. Give T(n).") {
			n := reInts(t, q, `For n = (\d+).*Give T\(n\)\.`)[0]
			return strconv.Itoa(n * (refFloorLog2(n) + 1))
		}
		if strings.Contains(q, "T(n) = 4T(n/2) + n^2. Give T(n).") {
			n := reInts(t, q, `For n = (\d+).*Give T\(n\)\.`)[0]
			return strconv.Itoa(n * n * (refFloorLog2(n) + 1))
		}
		if strings.Contains(q, "How many leaves does the tree have") {
			m := reInts(t, q, `T\(n\) = (\d+) T\(n/(\d+)\) has (\d+) levels`)
			return strconv.Itoa(refPow(m[0], m[2]))
		}
		if strings.Contains(q, "T(n) = 2T(n/2) + n^2. Give T(n).") {
			n := reInts(t, q, `For n = (\d+).*Give T\(n\)\.`)[0]
			return strconv.Itoa(2*n*n - n)
		}

	case "dsa.arrays.invariant":
		if strings.Contains(q, "Insertion sort has completed") && strings.Contains(q, "How many of these statements are guaranteed?") {
			lines := strings.Split(q, "\n")
			count := 0
			for _, line := range lines {
				if !(strings.HasPrefix(line, "(a) ") || strings.HasPrefix(line, "(b) ") || strings.HasPrefix(line, "(c) ") || strings.HasPrefix(line, "(d) ")) {
					continue
				}
				s := strings.TrimSpace(line[4:])
				trueStatement := strings.HasSuffix(s, "entries are sorted.") ||
					strings.Contains(s, "permutation of the original first") ||
					strings.Contains(s, "unchanged from the input.") ||
					strings.Contains(s, "number of insertions still to perform is a non-negative integer that decreases.")
				if trueStatement {
					count++
				}
			}
			return strconv.Itoa(count)
		}
		if strings.Contains(q, "Insertion sort starts with A = [") {
			arr := refIntList(t, q, `A = \[([0-9,]+)\]`)
			k := reInts(t, q, `performs (\d+) outer iterations`)[0]
			return joinInts(refInsertionSort(arr, k))
		}
		if strings.Contains(q, "A loop starts with i = 1 and j =") {
			length := reInts(t, q, `j = (\d+) and runs while i < j`)[0]
			i, j, count := 1, length, 0
			for i < j {
				i++
				j--
				count++
			}
			return strconv.Itoa(count)
		}
		if strings.Contains(q, "A loop runs while n > 1 and replaces n by floor(n/2)") {
			n := reInts(t, q, `Starting from n = (\d+)`)[0]
			count := 0
			for n > 1 {
				n /= 2
				count++
			}
			return strconv.Itoa(count)
		}
		if strings.Contains(q, "A loop starts with a gap of") && strings.Contains(q, "decreases the gap by 3") {
			gap := reInts(t, q, `starts with a gap of (\d+)`)[0]
			count := 0
			for gap > 0 {
				gap -= 3
				count++
			}
			return strconv.Itoa(count)
		}

	case "dsa.sorting.lower_bound":
		if strings.Contains(q, "distinguish every input permutation. How many leaves must its decision tree have at least?") {
			n := reInts(t, q, `comparison sort on (\d+) distinct keys`)[0]
			return strconv.Itoa(refFactorial(n))
		}
		if strings.Contains(q, "needs a decision tree with at least") && strings.Contains(q, "What is the minimum possible height of that tree?") {
			f := reInts(t, q, `at least (\d+) leaves`)[0]
			return strconv.Itoa(refCeilLog2(f))
		}
		if strings.Contains(q, "A comparison decision tree has height") && strings.Contains(q, "largest number of leaves it can have?") {
			h := reInts(t, q, `height (\d+)`)[0]
			return strconv.Itoa(refPow(2, h))
		}
		if strings.Contains(q, "Give the smallest height h with 2^h >=") {
			f := reInts(t, q, `at least n! = (\d+) leaves`)[0]
			return strconv.Itoa(refCeilLog2(f))
		}
		if strings.Contains(q, "How many input permutations does a comparison sort on") {
			n := reInts(t, q, `comparison sort on (\d+) distinct keys`)[0]
			return strconv.Itoa(refFactorial(n))
		}
		if strings.Contains(q, "What is the largest number of leaves a binary decision tree of height") {
			h := reInts(t, q, `height (\d+) can have`)[0]
			return strconv.Itoa(refPow(2, h))
		}
		if strings.Contains(q, "give the smallest height h of a binary tree with at least n! =") {
			f := reInts(t, q, `n! = (\d+) leaves`)[0]
			return strconv.Itoa(refCeilLog2(f))
		}

	case "dsa.sorting.merge":
		if strings.Contains(q, "A merge of the sorted runs L = [") {
			left := refIntList(t, q, `L = \[([0-9,]+)\]`)
			right := refIntList(t, q, `R = \[([0-9,]+)\]`)
			_, comparisons := refMerge(left, right)
			return strconv.Itoa(comparisons)
		}
		if strings.Contains(q, "Merge the sorted runs L = [") {
			left := refIntList(t, q, `L = \[([0-9,]+)\]`)
			right := refIntList(t, q, `R = \[([0-9,]+)\]`)
			merged, _ := refMerge(left, right)
			return joinInts(merged)
		}
		if strings.Contains(q, "T(n) = 2T(n/2) + n. For n =") {
			n := reInts(t, q, `For n = (\d+)`)[0]
			return strconv.Itoa(n * refFloorLog2(n))
		}
		if strings.Contains(q, "A merge sort recursion has") {
			k := reInts(t, q, `has (\d+) levels of splitting`)[0]
			return strconv.Itoa(k + 1)
		}
		if strings.Contains(q, "T(n) = 2T(n/2) + ") && strings.Contains(q, " n. For n =") {
			m := reInts(t, q, `T\(n\) = 2T\(n/2\) \+ (\d+) n\. For n = (\d+)`)
			return strconv.Itoa(m[0] * m[1] * refFloorLog2(m[1]))
		}
		if strings.Contains(q, "How many inversions does the array [") {
			arr := refIntList(t, q, `array \[([0-9,]+)\]`)
			count := 0
			for i := range arr {
				for j := i + 1; j < len(arr); j++ {
					if arr[i] > arr[j] {
						count++
					}
				}
			}
			return strconv.Itoa(count)
		}
		if strings.Contains(q, "A stable merge sorts the array [") {
			arr := refIntList(t, q, `the array \[([0-9,]+)\]`)
			key := reInts(t, q, `The key (\d+) is at`)[0]
			count := 0
			for _, v := range arr {
				if v < key {
					count++
				}
			}
			return strconv.Itoa(count)
		}
		if strings.Contains(q, "Merge L = [") {
			left := refIntList(t, q, `L = \[([0-9,]+)\]`)
			right := refIntList(t, q, `R = \[([0-9,]+)\]`)
			merged, _ := refMerge(left, right)
			return joinInts(merged)
		}

	case "dsa.sorting.quick":
		if strings.Contains(q, "Partition [") && strings.Contains(q, "Give the array after the partition") {
			arr := refIntList(t, q, `Partition \[([0-9,]+)\]`)
			after, _ := refLomuto(arr)
			return joinInts(after)
		}
		if strings.Contains(q, "Partition [") && strings.Contains(q, "At what 1-based position does the pivot end?") {
			arr := refIntList(t, q, `Partition \[([0-9,]+)\]`)
			_, pivot := refLomuto(arr)
			return strconv.Itoa(pivot + 1)
		}
		if strings.Contains(q, "Quicksort always chooses the last element as pivot") {
			n := reInts(t, q, `array of (\d+) distinct keys`)[0]
			return strconv.Itoa(n * (n - 1) / 2)
		}
		if strings.Contains(q, "Quicksort satisfies T(1) = 0 and T(n) = T(n-1) + (n-1)") {
			n := reInts(t, q, `Give T\((\d+)\)`)[0]
			return strconv.Itoa(n * (n - 1) / 2)
		}
		if strings.Contains(q, "The expected number of comparisons on") && strings.Contains(q, "Give C(") {
			n := reInts(t, q, `comparisons on (\d+) distinct keys`)[0]
			rat := new(big.Rat)
			for i := 1; i <= n; i++ {
				term := new(big.Rat).SetFrac64(int64(2*(n+1)), int64(i))
				rat.Add(rat, term)
			}
			rat.Sub(rat, new(big.Rat).SetInt64(int64(4*n)))
			return rat.RatString()
		}
		if strings.Contains(q, "pivot lies in the middle half") {
			return "1/2"
		}
		if strings.Contains(q, "asymptotically c n ln n for a constant c") {
			return "2"
		}

	case "dsa.sorting.heap":
		if strings.Contains(q, "index of the parent of the node at index") {
			i := reInts(t, q, `at index (\d+)\?`)[0]
			return strconv.Itoa(i / 2)
		}
		if strings.Contains(q, "Give the two child indices of the node at index") {
			i := reInts(t, q, `at index (\d+)`)[0]
			return fmt.Sprintf("%d,%d", 2*i, 2*i+1)
		}
		if strings.Contains(q, "A complete binary heap holds n =") && strings.Contains(q, "height of the heap") {
			n := reInts(t, q, `n = (\d+) nodes`)[0]
			return strconv.Itoa(refFloorLog2(n))
		}
		if strings.Contains(q, "is a valid max-heap. Its root") && strings.Contains(q, "is replaced by 0, then sift-down repairs the heap") {
			arr := refIntList(t, q, `The array \[([0-9,]+)\]`)
			heap := append([]int(nil), arr...)
			heap[0] = 0
			for i := 0; ; {
				left, right, largest := 2*i+1, 2*i+2, i
				if left < len(heap) && heap[left] > heap[largest] {
					largest = left
				}
				if right < len(heap) && heap[right] > heap[largest] {
					largest = right
				}
				if largest == i {
					break
				}
				heap[i], heap[largest] = heap[largest], heap[i]
				i = largest
			}
			return joinInts(heap)
		}
		if strings.Contains(q, "A complete binary heap holds n =") && strings.Contains(q, "How many leaves does it have?") {
			n := reInts(t, q, `n = (\d+) nodes`)[0]
			return strconv.Itoa(n - n/2)
		}
		if strings.Contains(q, "build-heap sifts down every internal node") {
			n := reInts(t, q, `For n = (\d+)`)[0]
			return strconv.Itoa(n / 2)
		}
		if strings.Contains(q, "maximum number of comparisons in one sift-down") {
			n := reInts(t, q, `n = (\d+) node heap`)[0]
			return strconv.Itoa(2 * refFloorLog2(n))
		}
		if strings.Contains(q, "Heapsort removes the maximum from an n =") {
			n := reInts(t, q, `n = (\d+) node heap`)[0]
			return strconv.Itoa(n - 1)
		}

	case "dsa.search.binary":
		if strings.Contains(q, "Binary search runs on a sorted array of n =") {
			n := reInts(t, q, `n = (\d+) elements`)[0]
			return strconv.Itoa(refFloorLog2(n) + 1)
		}
		if strings.Contains(q, "A binary-search loop has n =") {
			m := reInts(t, q, `n = (\d+) candidate positions\. After (\d+) halvings`)
			return strconv.Itoa(refCeilDiv(m[0], 1<<m[1]))
		}
		if strings.Contains(q, "first occurrence of") {
			arr := refIntList(t, q, `A = \[([0-9,]+)\]`)
			target := reInts(t, q, `first occurrence of (\d+)`)[0]
			for i, v := range arr {
				if v == target {
					return strconv.Itoa(i + 1)
				}
			}
		}
		if strings.Contains(q, "last occurrence of") {
			arr := refIntList(t, q, `A = \[([0-9,]+)\]`)
			target := reInts(t, q, `last occurrence of (\d+)`)[0]
			last := -1
			for i, v := range arr {
				if v == target {
					last = i
				}
			}
			return strconv.Itoa(last + 1)
		}
		if strings.Contains(q, "finds the insertion point of") {
			arr := refIntList(t, q, `A = \[([0-9,]+)\]`)
			target := reInts(t, q, `insertion point of (\d+)`)[0]
			pos := 1
			for _, v := range arr {
				if v < target {
					pos++
				}
			}
			return strconv.Itoa(pos)
		}

	case "dsa.hashing":
		if strings.Contains(q, "linear probing holds n =") && strings.Contains(q, "unsuccessful search") {
			m := reInts(t, q, `n = (\d+) keys in m = (\d+) buckets`)
			alpha := float64(m[0]) / float64(m[1])
			v := 0.5 * (1 + 1/((1-alpha)*(1-alpha)))
			return fmt.Sprintf("%.2f", v)
		}
		if strings.Contains(q, "linear probing holds n =") && strings.Contains(q, "successful search") {
			m := reInts(t, q, `n = (\d+) keys in m = (\d+) buckets`)
			alpha := float64(m[0]) / float64(m[1])
			v := 0.5 * (1 + 1/(1-alpha))
			return fmt.Sprintf("%.2f", v)
		}
		if strings.Contains(q, "separate-chaining hash table holds n =") {
			m := reInts(t, q, `n = (\d+) keys in m = (\d+) buckets`)
			v := float64(m[0]) / float64(m[1])
			return fmt.Sprintf("%.2f", v)
		}
		if strings.Contains(q, "are inserted into a table with m =") {
			keys := refIntList(t, q, `The keys \[([0-9,]+)\]`)
			m := reInts(t, q, `with m = (\d+) buckets`)[0]
			counts := make([]int, m)
			for _, k := range keys {
				counts[k%m]++
			}
			if strings.Contains(q, "How many colliding pairs") {
				collisions := 0
				for _, c := range counts {
					collisions += c * (c - 1) / 2
				}
				return strconv.Itoa(collisions)
			}
			nonempty := 0
			for _, c := range counts {
				if c > 0 {
					nonempty++
				}
			}
			return strconv.Itoa(m - nonempty)
		}
		if strings.Contains(q, "A hash table starts at capacity 1") && strings.Contains(q, "how many keys are reinserted in total?") {
			n := reInts(t, q, `Over n = (\d+) insertions`)[0]
			return strconv.Itoa(n - 1)
		}
		if strings.Contains(q, "A hash table starts at capacity 1") && strings.Contains(q, "how many resizes does it perform?") {
			k := reInts(t, q, `2\^(\d+) keys`)[0]
			return strconv.Itoa(k)
		}
		if strings.Contains(q, "A hash table at capacity n =") {
			n := reInts(t, q, `n = (\d+) is full`)[0]
			return strconv.Itoa(n)
		}

	case "dsa.trees.bst":
		if strings.Contains(q, "Give the height of the resulting tree") {
			values := refIntList(t, q, `keys \[([0-9,]+)\]`)
			return strconv.Itoa(refBSTHeight(refBSTBuild(values)))
		}
		if strings.Contains(q, "How many key comparisons does a search for") {
			values := refIntList(t, q, `keys \[([0-9,]+)\]`)
			key := reInts(t, q, `search for (\d+)`)[0]
			return strconv.Itoa(refBSTComparisons(refBSTBuild(values), key))
		}
		if strings.Contains(q, "How many nodes have both a left and a right child?") {
			values := refIntList(t, q, `keys \[([0-9,]+)\]`)
			return strconv.Itoa(refBSTTwoChild(refBSTBuild(values)))
		}
		if strings.Contains(q, "its key is replaced by its inorder successor") {
			keys := refIntList(t, q, `contains the keys \[([0-9,]+)\]`)
			key := reInts(t, q, `node with key (\d+)`)[0]
			sort.Ints(keys)
			for _, v := range keys {
				if v > key {
					return strconv.Itoa(v)
				}
			}
		}

	case "dsa.trees.balanced":
		if strings.Contains(q, "Insert the keys [") && strings.Contains(q, "balance factor of the root") {
			values := refIntList(t, q, `keys \[([0-9,]+)\]`)
			root := refAVLBuild(values)
			return strconv.Itoa(refAVLH(root.left) - refAVLH(root.right))
		}
		if strings.Contains(q, "Insert the keys [") && strings.Contains(q, "final height of the tree") {
			values := refIntList(t, q, `keys \[([0-9,]+)\]`)
			return strconv.Itoa(refAVLBuild(values).height)
		}
		if strings.Contains(q, "Let N(h) be the minimum number of nodes") {
			h := reInts(t, q, `Give N\((\d+)\)`)[0]
			nodes := []int{1, 2}
			for i := 2; i <= h; i++ {
				nodes = append(nodes, nodes[i-1]+nodes[i-2]+1)
			}
			return strconv.Itoa(nodes[h])
		}
		if strings.Contains(q, "A red-black tree holds n =") {
			n := reInts(t, q, `n = (\d+) keys`)[0]
			return strconv.Itoa(int(math.Floor(2 * math.Log2(float64(n+1)))))
		}
		if strings.Contains(q, "A red-black tree has b =") {
			return "1"
		}

	case "dsa.sets.unionfind":
		if strings.Contains(q, "A disjoint-set structure has elements 1 through") {
			n := reInts(t, q, `elements 1 through (\d+)`)[0]
			parent := make([]int, n+1)
			for i := range parent {
				parent[i] = i
			}
			find := func(x int) int {
				for parent[x] != x {
					x = parent[x]
				}
				return x
			}
			for _, m := range regexp.MustCompile(`union\((\d+),(\d+)\)`).FindAllStringSubmatch(q, -1) {
				x, _ := strconv.Atoi(m[1])
				y, _ := strconv.Atoi(m[2])
				rx, ry := find(x), find(y)
				if rx != ry {
					parent[ry] = rx
				}
			}
			return joinInts(parent[1:])
		}
		if strings.Contains(q, "uses union by size on n =") {
			n := reInts(t, q, `n = (\d+) elements`)[0]
			return strconv.Itoa(refFloorLog2(n))
		}
		if strings.Contains(q, "One find(1) is performed with path compression") {
			k := reInts(t, q, `chain 1 -> 2 -> \.\.\. -> (\d+)`)[0]
			parent := make([]int, k+1)
			for i := 1; i <= k; i++ {
				if i < k {
					parent[i] = i + 1
				} else {
					parent[i] = i
				}
			}
			changes := 0
			path := []int{}
			for x := 1; x != k; x = parent[x] {
				path = append(path, x)
			}
			for _, x := range path {
				if x == k-1 {
					continue
				}
				if parent[x] != k {
					parent[x] = k
					changes++
				}
			}
			return strconv.Itoa(changes)
		}
		if strings.Contains(q, "Without path compression, how many parent pointers does find(1) follow") {
			k := reInts(t, q, `chain 1 -> 2 -> \.\.\. -> (\d+)`)[0]
			return strconv.Itoa(k - 1)
		}

	case "dsa.graphs.traversal":
		if strings.Contains(q, "Breadth-first search starts at") {
			start, adj, _ := dsGraphFromQuestion(t, q)
			return lettersOf(refBFS(start, adj))
		}
		if strings.Contains(q, "Depth-first search starts at") {
			start, adj, _ := dsGraphFromQuestion(t, q)
			return lettersOf(refDFS(start, adj))
		}
		if strings.Contains(q, "stored as adjacency lists") {
			e := reInts(t, q, `E = (\d+) edges`)[0]
			return strconv.Itoa(2 * e)
		}
		if strings.Contains(q, "stored as an adjacency matrix") {
			n := reInts(t, q, `V = (\d+) vertices`)[0]
			return strconv.Itoa(n * n)
		}

	case "dsa.graphs.shortest":
		if strings.Contains(q, "Run Dijkstra from A") {
			lastLetter := regexp.MustCompile(`vertices A through ([A-Z])`).FindStringSubmatch(q)[1][0]
			n := int(lastLetter-'A') + 1
			edgeRe := regexp.MustCompile(`([A-Z])->([A-Z]) \((\d+)\)`)
			adj := make([][][2]int, n)
			for _, m := range edgeRe.FindAllStringSubmatch(q, -1) {
				u := int(m[1][0] - 'A')
				v := int(m[2][0] - 'A')
				w, _ := strconv.Atoi(m[3])
				adj[u] = append(adj[u], [2]int{v, w})
			}
			const inf = int(^uint(0) >> 2)
			dist := make([]int, n)
			for i := range dist {
				dist[i] = inf
			}
			dist[0] = 0
			used := make([]bool, n)
			for iter := 0; iter < n; iter++ {
				u := -1
				for i := 0; i < n; i++ {
					if !used[i] && (u == -1 || dist[i] < dist[u]) {
						u = i
					}
				}
				if u == -1 || dist[u] == inf {
					break
				}
				used[u] = true
				for _, e := range adj[u] {
					if dist[u]+e[1] < dist[e[0]] {
						dist[e[0]] = dist[u] + e[1]
					}
				}
			}
			return joinInts(dist)
		}
		if strings.Contains(q, "Dijkstra with a binary heap performs one extract-minimum per vertex") {
			n := reInts(t, q, `V = (\d+) vertices`)[0]
			return strconv.Itoa(n)
		}
		if strings.Contains(q, "How many edge relaxation attempts does Dijkstra make in the worst case") {
			e := reInts(t, q, `E = (\d+) edges`)[0]
			return strconv.Itoa(e)
		}
		if strings.Contains(q, "An array-based Dijkstra scans all V distances") {
			n := reInts(t, q, `V = (\d+) vertices`)[0]
			return strconv.Itoa(n * n)
		}
		if strings.Contains(q, "Bellman-Ford relaxes every edge once per round for V-1 rounds") {
			m := reInts(t, q, `V = (\d+) vertices and E = (\d+) edges`)
			return strconv.Itoa(m[1] * (m[0] - 1))
		}

	case "dsa.graphs.mst":
		if strings.Contains(q, "How many edges does it reject because they close a cycle?") {
			m := reInts(t, q, `minimum spanning tree with (\d+) edges\. Kruskal examines (\d+) edges`)
			return strconv.Itoa(m[1] - m[0])
		}
		lastLetter := regexp.MustCompile(`vertices A through ([A-Z])`).FindStringSubmatch(q)[1][0]
		n := int(lastLetter-'A') + 1
		edgeRe := regexp.MustCompile(`e(\d+): ([A-Z])-([A-Z]) weight (\d+)`)
		type edge struct{ id, u, v, w int }
		var es []edge
		for _, m := range edgeRe.FindAllStringSubmatch(q, -1) {
			id, _ := strconv.Atoi(m[1])
			w, _ := strconv.Atoi(m[4])
			es = append(es, edge{id: id, u: int(m[2][0] - 'A'), v: int(m[3][0] - 'A'), w: w})
		}
		sort.Slice(es, func(i, j int) bool { return es[i].w < es[j].w })
		parent := make([]int, n)
		for i := range parent {
			parent[i] = i
		}
		find := func(x int) int {
			for parent[x] != x {
				x = parent[x]
			}
			return x
		}
		chosen := []int{}
		total, examined := 0, 0
		for _, e := range es {
			examined++
			ru, rv := find(e.u), find(e.v)
			if ru != rv {
				parent[ru] = rv
				chosen = append(chosen, e.id)
				total += e.w
				if len(chosen) == n-1 {
					break
				}
			}
		}
		if strings.Contains(q, "Give the total weight of a minimum spanning tree.") {
			return strconv.Itoa(total)
		}
		if strings.Contains(q, "Give the accepted edges in the order Kruskal accepts them") {
			parts := make([]string, len(chosen))
			for i, id := range chosen {
				parts[i] = fmt.Sprintf("e%d", id)
			}
			return strings.Join(parts, ",")
		}
		if strings.Contains(q, "How many edges does it examine before the spanning tree is complete?") {
			return strconv.Itoa(examined)
		}
	}
	t.Fatalf("no recomputation for %s: %s", id, q)
	return ""
}

func TestDSAAnswersRecomputeFromQuestion(t *testing.T) {
	rand.Seed(20261221)
	for _, id := range allConceptIDs {
		kind := kindFor(id)
		t.Run(id, func(t *testing.T) {
			gen := &dsaGen{kind: kind}
			for kp := 1; kp <= 3; kp++ {
				checked, proofs := 0, 0
				for i := 0; i < 300 && checked < 40; i++ {
					p := gen.Generate(generator.GeneratorContext{Difficulty: rand.Float64(), KPOrdinal: kp})
					if p.GradingType == "proof" {
						proofs++
						continue
					}
					checked++
					want := recomputeDSA(t, id, p)
					if p.Answer != want {
						t.Fatalf("kp%d answer %q, recomputed %q\nquestion: %s", kp, p.Answer, want, p.Question)
					}
				}
				if checked == 0 && proofs == 0 {
					t.Fatalf("kp%d produced no items", kp)
				}
			}
		})
	}
}
