package main

import "fmt"

type Node struct {
	key  int
	val  int
	prev *Node
	next *Node
}

type LRUCache struct {
	cap   int
	items map[int]*Node
	head  *Node
	tail  *Node
}

func Constructor(capacity int) LRUCache {
	return LRUCache{
		cap:   capacity,
		items: make(map[int]*Node),
	}
}

func (this *LRUCache) Get(key int) int {
	node, ok := this.items[key]
	if !ok {
		return -1
	}

	if node == this.head {
		return node.val
	}

	if node == this.tail {
		this.tail = node.prev
		this.tail.next = nil
	} else {
		node.prev.next = node.next
		node.next.prev = node.prev
	}

	node.prev = nil
	node.next = this.head
	this.head.prev = node
	this.head = node

	return node.val
}

func (this *LRUCache) Put(key int, value int) {
	if node, ok := this.items[key]; ok {
		node.val = value
		this.Get(key)
		return
	}

	if len(this.items) == this.cap {
		delete(this.items, this.tail.key)
		if this.head == this.tail {
			this.head = nil
			this.tail = nil
		} else {
			this.tail = this.tail.prev
			this.tail.next = nil
		}
	}

	newNode := &Node{key: key, val: value}
	if this.head == nil {
		this.head = newNode
		this.tail = newNode
	} else {
		newNode.next = this.head
		this.head.prev = newNode
		this.head = newNode
	}

	this.items[key] = newNode
}

func main() {
	cache := Constructor(2)

	cache.Put(1, 1)
	cache.Put(2, 2)
	fmt.Println(cache.Get(1))
	cache.Put(3, 3)
	fmt.Println(cache.Get(2))
	cache.Put(4, 4)
	fmt.Println(cache.Get(1))
	fmt.Println(cache.Get(3))
	fmt.Println(cache.Get(4))
}
