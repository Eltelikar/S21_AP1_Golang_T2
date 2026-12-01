package LRUcache

import "testing"

func TestCacheSetGet(t *testing.T) {
	cache := newCache[string, int](3)

	cache.Set("apple", 10)

	value, ok := cache.Get("apple")

	if !ok {
		t.Fatal("expected key to exist")
	}

	if value != 10 {
		t.Fatalf("expected value 10, got %d", value)
	}
}

func TestCacheSetGeInt(t *testing.T) {
	cache := newCache[int, string](3)

	cache.Set(33, "orange")

	value, ok := cache.Get(33)

	if !ok {
		t.Fatal("expected key to exist")
	}

	if value != "orange" {
		t.Fatalf("expected value \"orange\", got %s", value)
	}
}

func TestCacheGetMissing(t *testing.T) {
	cache := newCache[string, int](3)

	value, ok := cache.Get("banana")

	if ok {
		t.Fatal("expected key to not exist")
	}

	if value != 0 {
		t.Fatalf("expected zero value, got %d", value)
	}
}

func TestCacheEvictsOldest(t *testing.T) {
	cache := newCache[string, int](2)

	cache.Set("apple", 10)
	cache.Set("banana", 20)
	cache.Set("orange", 30)

	if _, ok := cache.Get("apple"); ok {
		t.Fatal("expected apple to not exist in cache")
	}

	if value, ok := cache.Get("banana"); !ok || value != 20 {
		t.Fatal("expected banana to exist in cache")
	}

	if value, ok := cache.Get("orange"); !ok || value != 30 {
		t.Fatal("expected orange to exist in cache")
	}
}

func TestCacheEvictsLeastRecentlyUsed(t *testing.T) {
	cache := newCache[string, int](2)

	cache.Set("apple", 10)
	cache.Set("banana", 20)
	_, ok := cache.Get("apple")
	if !ok {
		t.Fatal("expected apple to exist")
	}

	cache.Set("orange", 30)

	if _, ok := cache.Get("banana"); ok {
		t.Fatal("expected banana to not exist in cache")
	}

	if value, ok := cache.Get("apple"); !ok || value != 10 {
		t.Fatal("expected apple to exist in cache")
	}

	if value, ok := cache.Get("orange"); !ok || value != 30 {
		t.Fatal("expected orange to exist in cache")
	}
}
