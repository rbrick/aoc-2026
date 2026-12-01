package main

import (
	"bufio"
	"container/heap"
	"fmt"
	"io"
	"strconv"
)

type Counter struct {
	counts map[int]int
	values []int
	min    bool
}

func (m *Counter) Len() int {
	return len(m.values)
}

func (m *Counter) Less(i, j int) bool {
	if m.min {
		return m.counts[m.values[i]] < m.counts[m.values[j]]
	}
	return m.counts[m.values[i]] > m.counts[m.values[j]]
}

func (m *Counter) Swap(i, j int) {
	m.values[i], m.values[j] = m.values[j], m.values[i]
}

func (m *Counter) Push(x any) {
	v, ok := x.(int)
	if !ok {
		return
	}
	_, present := m.counts[v]
	if !present {
		m.values = append(m.values, v)
	}
	m.counts[v]++
}

func (m *Counter) Pop() any {
	last := m.values[len(m.values)-1]
	m.values = m.values[:len(m.values)-1]
	delete(m.counts, last)
	return last
}

func NewCounter(minHeap bool) *Counter {
	return &Counter{
		counts: make(map[int]int),
		values: make([]int, 0),
		min:    minHeap,
	}
}

type Solution struct {
	counter *Counter
}

func (s *Solution) init(reader io.Reader) {
	buffer := bufio.NewScanner(reader)
	counter := NewCounter(false)
	for buffer.Scan() {
		line := buffer.Text()
		if line == "\n" || line == "" {
			continue
		}
		id, err := strconv.Atoi(line)
		if err != nil {
			continue
		}
		counter.Push(id)
	}
	s.counter = counter
}

func (s *Solution) PartOne(reader io.Reader) string {
	s.init(reader)
	heap.Init(s.counter)
	solution := heap.Pop(s.counter).(int) * heap.Pop(s.counter).(int) * heap.Pop(s.counter).(int)
	return fmt.Sprintf("%d", solution)
}

func (s *Solution) PartTwo(reader io.Reader) string {
	s.counter.min = true
	heap.Init(s.counter)
	solution := heap.Pop(s.counter).(int) * heap.Pop(s.counter).(int) * heap.Pop(s.counter).(int)
	return fmt.Sprintf("%d", solution)
}
