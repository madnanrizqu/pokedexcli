package pokecache

import (
	"testing"
	"bytes"
)

func TestCacheGet(t *testing.T) {
	cache := NewCache()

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
	cache := NewCache()

	key := "aa"
	result, ok := cache.Get(key)
	if ok {
		t.Fatalf("key %v is supposed to be not found", key)
	}
	if result != nil {
		t.Fatalf("key %v value is supposed to be nil but got: %v", key, result)
	}
}

func TestCacheAddOverride(t *testing.T) {
	cache := NewCache()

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
	cache := NewCache()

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