package main

import (
	"fmt"
	"runtime"
)

type node struct {
	value int
	next  *node
}

// build allocates a linked list of n nodes on the heap
func build(n int) *node {
	var head *node
	for i := 0; i < n; i++ {
		head = &node{value: i, next: head}
	}
	return head
}

func heapMB() float64 {
	var m runtime.MemStats
	runtime.ReadMemStats(&m)
	return float64(m.HeapAlloc) / 1024 / 1024
}

func main() {
	fmt.Printf("start:       %6.2f MB\n", heapMB())

	list := build(1_000_000)
	fmt.Printf("after alloc: %6.2f MB\n", heapMB())
	runtime.KeepAlive(list)

	// No free(), no delete: once nothing points to the list, the GC reclaims it
	list = nil
	runtime.GC() // you never need this in real code, it is here to see the effect now
	fmt.Printf("after GC:    %6.2f MB\n", heapMB())
}
