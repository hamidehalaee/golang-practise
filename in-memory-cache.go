package main

import (
	"errors"
	"fmt"
	"sync"
)

type Key string
type Value string

type ValueWriter interface {
	Set(k Key, v Value)
}

type ValueReader interface {
	Get(k Key) (Value, error)
}

// Thread-safe in-memory cache
type Cache struct {
	mu    sync.RWMutex
	store map[Key]Value
}

func NewCache() *Cache {
	return &Cache{
		store: make(map[Key]Value),
	}
}

func (c *Cache) Set(k Key, v Value) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.store[k] = v
}

func (c *Cache) Get(k Key) (Value, error) {
	c.mu.RLock()
	defer c.mu.RUnlock()

	if val, ok := c.store[k]; ok {
		return val, nil
	}
	return "", errors.New("key not found")
}

// Fixed: was []Key] → should be []Key)
func ReadValues(r ValueReader, keys []Key) ([]Value, error) {
	values := make([]Value, len(keys))
	for i, k := range keys {
		v, err := r.Get(k)
		if err != nil {
			return nil, err
		}
		values[i] = v
	}
	return values, nil
}

func WriteValues(w ValueWriter, keys []Key, values []Value) {
	for i, k := range keys {
		w.Set(k, values[i])
	}
}

// Test
func main() {
	keys := []Key{"potato", "broccoli", "carrot", "banana", "potato", "banana"}
	values := []Value{"0.45", "1.5", "0.75", "2", "0.35", "2.4"}

	cache := NewCache()
	WriteValues(cache, keys, values)

	result, err := ReadValues(cache, keys)
	if err != nil {
		fmt.Println("Error:", err)
		return
	}

	fmt.Println("Latest values in cache:")
	for i, k := range keys {
		fmt.Printf("%s => %s\n", k, result[i])
	}
}