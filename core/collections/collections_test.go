package collections_test

import (
	"slices"
	"sync"
	"testing"

	"github.com/promovaweb/go-sdk/core/collections"
)

func TestQueue(t *testing.T) {
	q := collections.NewQueue[int]()
	if !q.IsEmpty() || q.Len() != 0 {
		t.Fatalf("expected empty queue, got len=%d", q.Len())
	}
	if _, ok := q.Pop(); ok {
		t.Fatal("expected Pop on empty queue to return false")
	}
	if _, ok := q.Peek(); ok {
		t.Fatal("expected Peek on empty queue to return false")
	}

	for i := 1; i <= 150; i++ {
		q.Push(i)
	}
	if q.Len() != 150 || q.IsEmpty() {
		t.Fatalf("expected len 150, got %d", q.Len())
	}
	if v, ok := q.Peek(); !ok || v != 1 {
		t.Fatalf("expected Peek 1, got %d (%v)", v, ok)
	}

	// Test early break and full iteration with All()
	var firstThree []int
	for v := range q.All() {
		firstThree = append(firstThree, v)
		if len(firstThree) == 3 {
			break
		}
	}
	if !slices.Equal(firstThree, []int{1, 2, 3}) {
		t.Fatalf("unexpected firstThree: %v", firstThree)
	}

	// Pop enough elements to trigger internal compaction
	for i := 1; i <= 100; i++ {
		v, ok := q.Pop()
		if !ok || v != i {
			t.Fatalf("expected %d, got %d (%v)", i, v, ok)
		}
	}
	if q.Len() != 50 {
		t.Fatalf("expected len 50, got %d", q.Len())
	}

	var rest []int
	for v := range q.All() {
		rest = append(rest, v)
	}
	if len(rest) != 50 || rest[0] != 101 || rest[49] != 150 {
		t.Fatalf("unexpected remaining elements: len=%d first=%d last=%d", len(rest), rest[0], rest[len(rest)-1])
	}

	q.Clear()
	if !q.IsEmpty() || q.Len() != 0 {
		t.Fatalf("expected empty queue after Clear, got len=%d", q.Len())
	}
}

func TestDeque(t *testing.T) {
	d := collections.NewDeque[string]()
	if !d.IsEmpty() || d.Len() != 0 {
		t.Fatalf("expected empty deque")
	}
	if _, ok := d.PopFront(); ok {
		t.Fatal("expected PopFront false on empty")
	}
	if _, ok := d.PopBack(); ok {
		t.Fatal("expected PopBack false on empty")
	}
	if _, ok := d.PeekFront(); ok {
		t.Fatal("expected PeekFront false on empty")
	}
	if _, ok := d.PeekBack(); ok {
		t.Fatal("expected PeekBack false on empty")
	}

	d.PushBack("b")
	d.PushFront("a")
	d.PushBack("c")
	d.PushFront("0")

	got := slices.Collect(d.All())
	if !slices.Equal(got, []string{"0", "a", "b", "c"}) {
		t.Fatalf("unexpected deque order: %v", got)
	}

	if v, ok := d.PeekFront(); !ok || v != "0" {
		t.Fatalf("expected PeekFront 0, got %q (%v)", v, ok)
	}
	if v, ok := d.PeekBack(); !ok || v != "c" {
		t.Fatalf("expected PeekBack c, got %q (%v)", v, ok)
	}

	// Grow beyond initial capacity
	for i := 0; i < 20; i++ {
		d.PushBack("x")
		d.PushFront("y")
	}
	if d.Len() != 44 {
		t.Fatalf("expected len 44, got %d", d.Len())
	}

	if v, ok := d.PopFront(); !ok || v != "y" {
		t.Fatalf("expected PopFront y, got %q", v)
	}
	if v, ok := d.PopBack(); !ok || v != "x" {
		t.Fatalf("expected PopBack x, got %q", v)
	}

	d.Clear()
	if !d.IsEmpty() {
		t.Fatal("expected empty deque after Clear")
	}
}

func TestPriorityQueue(t *testing.T) {
	pq := collections.NewPriorityQueue(func(a, b int) bool { return a < b })
	if !pq.IsEmpty() || pq.Len() != 0 {
		t.Fatal("expected empty priority queue")
	}
	if _, ok := pq.Pop(); ok {
		t.Fatal("expected Pop false on empty")
	}
	if _, ok := pq.Peek(); ok {
		t.Fatal("expected Peek false on empty")
	}

	input := []int{42, 7, 19, 3, 99, 1, 15, 7}
	for _, v := range input {
		pq.Push(v)
	}
	if pq.Len() != len(input) {
		t.Fatalf("expected len %d, got %d", len(input), pq.Len())
	}
	if v, ok := pq.Peek(); !ok || v != 1 {
		t.Fatalf("expected Peek 1, got %d (%v)", v, ok)
	}

	var sorted []int
	for !pq.IsEmpty() {
		v, ok := pq.Pop()
		if !ok {
			t.Fatal("unexpected Pop failure")
		}
		sorted = append(sorted, v)
	}
	want := []int{1, 3, 7, 7, 15, 19, 42, 99}
	if !slices.Equal(sorted, want) {
		t.Fatalf("got %v, want %v", sorted, want)
	}

	pq.Push(10)
	pq.Clear()
	if !pq.IsEmpty() {
		t.Fatal("expected empty after Clear")
	}
}

func TestRingBuffer(t *testing.T) {
	rb := collections.NewRingBuffer[int](3)
	if rb.Cap() != 3 || rb.Len() != 0 || !rb.IsEmpty() || rb.IsFull() {
		t.Fatalf("unexpected initial state: len=%d cap=%d", rb.Len(), rb.Cap())
	}

	if !rb.TryPush(1) || !rb.TryPush(2) || !rb.TryPush(3) {
		t.Fatal("expected TryPush to succeed until full")
	}
	if rb.TryPush(4) {
		t.Fatal("expected TryPush to fail when full")
	}
	if !rb.IsFull() {
		t.Fatal("expected buffer to be full")
	}

	// Push overwrites oldest (1)
	rb.Push(4)
	if got := rb.Values(); !slices.Equal(got, []int{2, 3, 4}) {
		t.Fatalf("got Values %v, want [2 3 4]", got)
	}
	if got := slices.Collect(rb.All()); !slices.Equal(got, []int{2, 3, 4}) {
		t.Fatalf("got All %v, want [2 3 4]", got)
	}

	if v, ok := rb.Peek(); !ok || v != 2 {
		t.Fatalf("expected Peek 2, got %d (%v)", v, ok)
	}
	if v, ok := rb.Pop(); !ok || v != 2 {
		t.Fatalf("expected Pop 2, got %d (%v)", v, ok)
	}
	if rb.Len() != 2 || rb.IsFull() {
		t.Fatalf("unexpected len %d after Pop", rb.Len())
	}

	rb.Clear()
	if !rb.IsEmpty() || rb.Len() != 0 {
		t.Fatal("expected empty ring buffer after Clear")
	}
}

func TestStack(t *testing.T) {
	s := collections.NewStack[int]()
	if !s.IsEmpty() || s.Len() != 0 {
		t.Fatal("expected empty stack")
	}
	if _, ok := s.Pop(); ok {
		t.Fatal("expected Pop false on empty stack")
	}

	s.Push(10)
	s.Push(20)
	s.Push(30)

	if v, ok := s.Peek(); !ok || v != 30 {
		t.Fatalf("expected Peek 30, got %d (%v)", v, ok)
	}
	if got := slices.Collect(s.All()); !slices.Equal(got, []int{30, 20, 10}) {
		t.Fatalf("expected LIFO order [30 20 10], got %v", got)
	}

	for _, want := range []int{30, 20, 10} {
		v, ok := s.Pop()
		if !ok || v != want {
			t.Fatalf("expected %d, got %d (%v)", want, v, ok)
		}
	}
	if !s.IsEmpty() {
		t.Fatal("expected empty stack")
	}

	s.Push(1)
	s.Clear()
	if !s.IsEmpty() {
		t.Fatal("expected empty stack after Clear")
	}
}

func TestList(t *testing.T) {
	l := collections.NewList[string]()
	if !l.IsEmpty() || l.Len() != 0 {
		t.Fatal("expected empty list")
	}

	nB := l.PushBack("b")
	nA := l.PushFront("a")
	nD := l.PushBack("d")
	nC := l.InsertBefore("c", nD)
	l.InsertAfter("b2", nB)

	if got := slices.Collect(l.All()); !slices.Equal(got, []string{"a", "b", "b2", "c", "d"}) {
		t.Fatalf("unexpected list order: %v", got)
	}
	if l.Len() != 5 {
		t.Fatalf("expected len 5, got %d", l.Len())
	}
	if nA.Next() != nB || nB.Prev() != nA {
		t.Fatal("broken doubly-linked pointers")
	}

	found := l.Find(func(v string) bool { return v == "c" })
	if found != nC {
		t.Fatalf("expected Find to return nC, got %v", found)
	}

	removed := l.Remove(nB)
	if removed != "b" || l.Len() != 4 {
		t.Fatalf("unexpected Remove result: %q, len=%d", removed, l.Len())
	}
	if got := slices.Collect(l.All()); !slices.Equal(got, []string{"a", "b2", "c", "d"}) {
		t.Fatalf("unexpected list after Remove: %v", got)
	}

	l.Clear()
	if !l.IsEmpty() || l.Front() != nil || l.Back() != nil {
		t.Fatal("expected empty list after Clear")
	}
}

func TestSet(t *testing.T) {
	a := collections.NewSet(1, 2, 3, 2)
	b := collections.NewSet(3, 4, 5)

	if a.Len() != 3 || !a.Has(2) || a.Has(9) {
		t.Fatalf("unexpected set a state: len=%d", a.Len())
	}

	a.Add(6)
	a.Remove(6)
	if a.Has(6) {
		t.Fatal("expected 6 to be removed")
	}

	union := a.Union(b).Values()
	slices.Sort(union)
	if !slices.Equal(union, []int{1, 2, 3, 4, 5}) {
		t.Fatalf("unexpected Union: %v", union)
	}

	inter := a.Intersect(b).Values()
	slices.Sort(inter)
	if !slices.Equal(inter, []int{3}) {
		t.Fatalf("unexpected Intersect: %v", inter)
	}

	diff := a.Difference(b).Values()
	slices.Sort(diff)
	if !slices.Equal(diff, []int{1, 2}) {
		t.Fatalf("unexpected Difference: %v", diff)
	}

	iterVals := slices.Collect(a.All())
	slices.Sort(iterVals)
	if !slices.Equal(iterVals, []int{1, 2, 3}) {
		t.Fatalf("unexpected All: %v", iterVals)
	}

	a.Clear()
	if !a.IsEmpty() {
		t.Fatal("expected empty set after Clear")
	}
}

func TestSyncWrappersRace(t *testing.T) {
	const workers = 8
	const perWorker = 100

	t.Run("SyncQueue", func(t *testing.T) {
		sq := collections.NewSyncQueue[int]()
		var wg sync.WaitGroup
		for w := 0; w < workers; w++ {
			wg.Add(1)
			go func(base int) {
				defer wg.Done()
				for i := 0; i < perWorker; i++ {
					sq.Push(base*perWorker + i)
					_, _ = sq.Peek()
					_ = sq.Len()
				}
			}(w)
		}
		wg.Wait()

		if sq.Len() != workers*perWorker {
			t.Fatalf("expected %d items, got %d", workers*perWorker, sq.Len())
		}

		snapCount := 0
		for range sq.All() {
			snapCount++
		}
		if snapCount != workers*perWorker {
			t.Fatalf("expected snapshot len %d, got %d", workers*perWorker, snapCount)
		}

		popped := 0
		var mu sync.Mutex
		for w := 0; w < workers; w++ {
			wg.Add(1)
			go func() {
				defer wg.Done()
				local := 0
				for {
					if _, ok := sq.Pop(); !ok {
						break
					}
					local++
				}
				mu.Lock()
				popped += local
				mu.Unlock()
			}()
		}
		wg.Wait()

		if popped != workers*perWorker || !sq.IsEmpty() {
			t.Fatalf("expected all %d items popped, got %d (empty=%v)", workers*perWorker, popped, sq.IsEmpty())
		}
	})

	t.Run("SyncStack", func(t *testing.T) {
		ss := collections.NewSyncStack[int]()
		var wg sync.WaitGroup
		for w := 0; w < workers; w++ {
			wg.Add(1)
			go func(base int) {
				defer wg.Done()
				for i := 0; i < perWorker; i++ {
					ss.Push(base*perWorker + i)
					_, _ = ss.Peek()
				}
			}(w)
		}
		wg.Wait()

		if ss.Len() != workers*perWorker {
			t.Fatalf("expected %d items, got %d", workers*perWorker, ss.Len())
		}

		for w := 0; w < workers; w++ {
			wg.Add(1)
			go func() {
				defer wg.Done()
				for {
					if _, ok := ss.Pop(); !ok {
						return
					}
				}
			}()
		}
		wg.Wait()
		if !ss.IsEmpty() {
			t.Fatal("expected empty SyncStack")
		}
	})

	t.Run("SyncSet", func(t *testing.T) {
		ss := collections.NewSyncSet[int]()
		var wg sync.WaitGroup
		for w := 0; w < workers; w++ {
			wg.Add(1)
			go func(base int) {
				defer wg.Done()
				for i := 0; i < perWorker; i++ {
					v := base*perWorker + i
					ss.Add(v)
					_ = ss.Has(v)
				}
			}(w)
		}
		wg.Wait()

		if ss.Len() != workers*perWorker {
			t.Fatalf("expected %d items, got %d", workers*perWorker, ss.Len())
		}
		if len(slices.Collect(ss.All())) != workers*perWorker {
			t.Fatal("unexpected SyncSet.All count")
		}
		ss.Remove(0)
		if ss.Has(0) {
			t.Fatal("expected 0 to be removed")
		}
		ss.Clear()
		if !ss.IsEmpty() {
			t.Fatal("expected empty SyncSet after Clear")
		}
	})
}

func TestSliceUtilities(t *testing.T) {
	nums := []int{1, 2, 3, 4, 5}

	doubled := collections.Map(nums, func(n int) int { return n * 2 })
	if !slices.Equal(doubled, []int{2, 4, 6, 8, 10}) {
		t.Fatalf("unexpected Map: %v", doubled)
	}

	evens := collections.Filter(nums, func(n int) bool { return n%2 == 0 })
	if !slices.Equal(evens, []int{2, 4}) {
		t.Fatalf("unexpected Filter: %v", evens)
	}

	sum := collections.Reduce(nums, 0, func(acc, n int) int { return acc + n })
	if sum != 15 {
		t.Fatalf("unexpected Reduce: %d", sum)
	}

	chunks := collections.Chunk(nums, 2)
	if len(chunks) != 3 || !slices.Equal(chunks[0], []int{1, 2}) || !slices.Equal(chunks[1], []int{3, 4}) || !slices.Equal(chunks[2], []int{5}) {
		t.Fatalf("unexpected Chunk: %v", chunks)
	}
	if collections.Chunk(nums, 0) != nil {
		t.Fatal("expected nil for Chunk with size 0")
	}

	uniq := collections.Unique([]string{"b", "a", "b", "c", "a"})
	if !slices.Equal(uniq, []string{"b", "a", "c"}) {
		t.Fatalf("unexpected Unique: %v", uniq)
	}

	grouped := collections.GroupBy([]string{"ant", "ape", "bat", "cat", "car"}, func(s string) byte { return s[0] })
	if !slices.Equal(grouped['a'], []string{"ant", "ape"}) || !slices.Equal(grouped['b'], []string{"bat"}) || !slices.Equal(grouped['c'], []string{"cat", "car"}) {
		t.Fatalf("unexpected GroupBy: %v", grouped)
	}
}
