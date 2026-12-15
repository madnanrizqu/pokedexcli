package pokecache_test

import (
	"testing"
	"bytes"
	"time"
	"github.com/madnanrizqu/pokedexcli/internal/pokecache"
)

func TestCacheGet(t *testing.T) {
	cache := pokecache.NewCache(5 * time.Second)

	val := []byte("hello")
	key := "aa"
	cache.Add(key, val)

	result, ok := cache.Get(key)
	if !ok {
		t.Fatalf("key %v not found", key)
	}
	if !bytes.Equal(result, val) {
		t.Fatalf("key %v expected: %v, got: %v", key, val, result)
	}
}

func TestCacheGetMissing(t *testing.T) {
	cache := pokecache.NewCache(5 * time.Second)

	key := "aa"
	result, ok := cache.Get(key)
	if ok {
		t.Fatalf("key %v is supposed to be not found", key)
	}
	if result != nil {
		t.Fatalf("key %v value is supposed to be nil but got: %v", key, result)
	}
}

func TestCacheGetExpired(t *testing.T) {
	interval := 100 * time.Millisecond
	cache := pokecache.NewCache(interval)

	val := []byte("hello")
	key := "aa"
	cache.Add(key, val)

	time.Sleep(3 * interval)

	result, ok := cache.Get(key)
	if ok {
		t.Fatalf("key %v supposed to be not found", key)
	}
	if result != nil {
		t.Fatalf("key %v value is supposed to be nil but got: %v", key, result)
	}
}

func TestCacheAddOverride(t *testing.T) {
	cache := pokecache.NewCache(5 * time.Second)

	val := []byte("hello")
	key := "aa"
	cache.Add(key, val)
	
	valOverride := []byte("world")
	cache.Add(key, valOverride)

	result, _ := cache.Get(key)

	if !bytes.Equal(result, valOverride) {
		t.Fatalf("key %v value expected: %v, got: %v", key, valOverride, result)
	}	
}

func TestCacheAddMultipleKeyNotOverride(t *testing.T) {
	cache := pokecache.NewCache(5 * time.Second)

	val := []byte("hello")
	key := "aa"
	cache.Add(key, val)
	
	keySecond := "bb"
	valSecond := []byte("world")
	cache.Add(keySecond, valSecond)

	result, ok := cache.Get(key)
	resultSecond, okSecond := cache.Get(keySecond)

	if !ok {
		t.Fatalf("key %v not found", key)
	}
	if !bytes.Equal(result, val) {
		t.Fatalf("key %v value expected: %v, got: %v", key, val, result)
	}
	if !okSecond {
		t.Fatalf("key %v not found", key)
	}
	if !bytes.Equal(resultSecond, valSecond) {
		t.Fatalf("key %v value expected: %v, got: %v", keySecond, valSecond, resultSecond)
	}		
}