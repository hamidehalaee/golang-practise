package main

import (
	"errors"
	"fmt"
)

type Node[T any] struct {
	value      T
	next, prev *Node[T]
}

// DoublyLinkedList is a generic doubly linked list
type DoublyLinkedList[T any] struct {
	size int
	head *Node[T] // points to the first node (nil if empty)
	tail *Node[T] // points to the last node (nil if empty)
}

func (l *DoublyLinkedList[T]) Add(index int, v T) error {
	currentSize := l.size
	if index < 0 || index > currentSize {
		return errors.New("index out of bounds")
	}
	newElement := &Node[T]{
		value: v,
	}
	l.size = currentSize + 1

	//list is empty
	if l.head == nil {
		l.head, l.tail = newElement, newElement
		return nil
	}

	//change head
	if index == 0 {
		newElement.next = l.head
		l.head.prev, l.head = newElement, newElement
		return nil
	}

	//change tail
	if index == currentSize {
		newElement.prev = l.tail
		l.tail.next, l.tail = newElement, newElement
		return nil
	}

	//find element at index
	current := l.head
	for i := 0; i < index; i++ {
		current = current.next
	}

	//insert element before current
	newElement.prev = current.prev
	newElement.next = current
	current.prev.next = newElement
	current.prev = newElement

	return nil
}

func (l *DoublyLinkedList[T]) AddElements(elements []struct{
	index int
	value T
}) error {
	for _, e := range elements {
		if err := l.Add(e.index, e.value); err != nil {
			return err
		}
	}

	return nil
}

func (l *DoublyLinkedList[T]) PrintForward() string {
	if l.size == 0 {
		return ""
	}
	current := l.head
	output := "HEAD"
	for current != nil {
		output = fmt.Sprintf("%s -> %v", output, current.value)
		current = current.next
	}

	return fmt.Sprintf("%s -> NULL", output)
}

func (l *DoublyLinkedList[T]) PrintReverse() string {
	if l.size == 0 {
		return ""
	}
	current := l.tail
	output := "NULL"
	for current != nil {
		output = fmt.Sprintf("%s <- %v", output, current.value)
		current = current.prev
	}
	return fmt.Sprintf("%s <- HEAD", output)
}

// This is how your code will be called.
// Your answer should respect the linked list order.
// You can edit this code to try different testing cases.

func main() {
	testCases := []struct {
		index int
		value string
	}{
		{index: 0, value: "C"},
		{index: 0, value: "A"},
		{index: 1, value: "B"},
		{index: 3, value: "D"},
	}
	dl := &DoublyLinkedList[string]{}
	err := dl.AddElements(testCases)
	forwardPrint:= dl.PrintForward()
	reversePrint:= dl.PrintReverse()
	fmt.Println("Error: ", err)
	fmt.Println("Print Forward: ", forwardPrint)
	fmt.Println("Print Reverse: ", reversePrint)
}