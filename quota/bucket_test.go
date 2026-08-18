package quota

import (
	"sync"
	"testing"
)

func TestBucketTakeAndRelease(t *testing.T) {
	b := NewBucket(1000)
	if !b.Take(300) {
		t.Fatalf("Take 300 should succeed")
	}
	if got := b.Used(); got != 300 {
		t.Fatalf("Used = %d", got)
	}
	if got := b.Remaining(); got != 700 {
		t.Fatalf("Remaining = %d", got)
	}
	if b.Take(800) {
		t.Fatalf("Take 800 over limit should fail")
	}
	if got := b.Used(); got != 300 {
		t.Fatalf("failed Take leaked: Used = %d", got)
	}
	if got := b.Refused(); got != 1 {
		t.Fatalf("Refused = %d", got)
	}
	b.Release(100)
	if got := b.Used(); got != 200 {
		t.Fatalf("after Release Used = %d", got)
	}
	b.Release(1000)
	if got := b.Used(); got != 0 {
		t.Fatalf("Release below zero clamped: Used = %d", got)
	}
}

func TestBucketHighWater(t *testing.T) {
	b := NewBucket(1000)
	b.Take(300)
	b.Take(500)
	b.Release(500)
	if got := b.HighWater(); got != 800 {
		t.Fatalf("HighWater = %d, want 800", got)
	}
	if got := b.UsageRatio(); got < 0.29 || got > 0.31 {
		t.Fatalf("UsageRatio = %v, want ~0.3", got)
	}
	b.Reset()
	if b.HighWater() != 0 || b.Used() != 0 || b.Refused() != 0 {
		t.Fatalf("Reset did not clear")
	}
}

func TestBucketSetLimit(t *testing.T) {
	b := NewBucket(1000)
	b.SetLimit(500)
	if b.Limit() != 500 {
		t.Fatalf("Limit = %d", b.Limit())
	}
	if b.Take(600) {
		t.Fatalf("Take over new limit should fail")
	}
	b.SetLimit(0) // ignored
	if b.Limit() != 500 {
		t.Fatalf("zero SetLimit should not change limit")
	}
}

func TestBucketZeroAndNegativeTake(t *testing.T) {
	b := NewBucket(0) // coerced
	if b.Limit() <= 0 {
		t.Fatalf("coerced limit = %d", b.Limit())
	}
	if !b.Take(0) {
		t.Fatalf("Take(0) should succeed")
	}
	if !b.Take(-5) {
		t.Fatalf("Take(neg) should succeed")
	}
	if b.Used() != 0 {
		t.Fatalf("Used after zero/neg = %d", b.Used())
	}
}

func TestTryTakeNAllOrNothing(t *testing.T) {
	b := NewBucket(1000)
	idxs, ok := b.TryTakeN([]int64{100, 200, 300})
	if !ok || len(idxs) != 3 {
		t.Fatalf("TryTakeN = %+v %v", idxs, ok)
	}
	if b.Used() != 600 {
		t.Fatalf("Used = %d", b.Used())
	}
	// next batch overflows -> should release all and fail
	_, ok2 := b.TryTakeN([]int64{600})
	if ok2 {
		t.Fatalf("overflow TryTakeN should fail")
	}
	if b.Used() != 600 {
		t.Fatalf("after failed TryTakeN Used = %d (should keep prior)", b.Used())
	}
}

func TestTryTakeNAtomicRollback(t *testing.T) {
	b := NewBucket(500)
	// 300 ok, 300 overflows -> rollback both
	idxs, ok := b.TryTakeN([]int64{300, 300})
	if ok || idxs != nil {
		t.Fatalf("TryTakeN = %+v %v", idxs, ok)
	}
	if b.Used() != 0 {
		t.Fatalf("rollback failed: Used = %d", b.Used())
	}
}

func TestCounterConcurrency(t *testing.T) {
	c := New(0) // coerced to default
	var wg sync.WaitGroup
	for i := 0; i < 100; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			c.Acquire()
		}()
	}
	wg.Wait()
	if got := c.Used(); got != 100 {
		t.Fatalf("Used = %d, want 100", got)
	}
	for i := 0; i < 100; i++ {
		c.Release()
	}
	if got := c.Used(); got != 0 {
		t.Fatalf("Used after release = %d", got)
	}
}

func TestFreeFunctions(t *testing.T) {
	if Remaining(10, 3) != 7 {
		t.Fatalf("Remaining = %d", Remaining(10, 3))
	}
	if Remaining(5, 5) != 0 {
		t.Fatalf("Remaining at limit = %d", Remaining(5, 5))
	}
	if Ratio(10, 5) != 0.5 {
		t.Fatalf("Ratio = %v", Ratio(10, 5))
	}
	if Ratio(0, 5) != 0 {
		t.Fatalf("Ratio zero limit = %v", Ratio(0, 5))
	}
	if WouldExceed(10, 8, 3) != true {
		t.Fatalf("WouldExceed wrong")
	}
	if WouldExceed(10, 8, 2) != false {
		t.Fatalf("WouldExceed wrong 2")
	}
	if got := Headroom(10, 7); got < 0.29 || got > 0.31 {
		t.Fatalf("Headroom = %v", got)
	}
}
