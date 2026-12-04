import (
	"container/heap"
	"fmt"
	"io"
	"log"
	"strings"
)

const Waypoints = "roygbv"

func distance(a, b rune) int {
	prevIdx, currIdx := strings.IndexRune(Waypoints, a), strings.IndexRune(Waypoints, b)
	distance := (currIdx - prevIdx + len(Waypoints)) % len(Waypoints)

	if distance == 0 {
		distance = len(Waypoints)
	}
	return distance
}

type Counter struct {
	counts   map[rune]int
	values   []rune
	lastRune rune
}

func (m *Counter) Len() int {
	return len(m.values)
}

func (m *Counter) Swap(i, j int) {
	m.values[i], m.values[j] = m.values[j], m.values[i]
}

func (m *Counter) Less(i, j int) bool {
	a, b := m.values[i], m.values[j]
	// countA, countB := m.counts[a], m.counts[b]
	distA, distB := distance(m.lastRune, a), distance(m.lastRune, b)
	return distA>distB
}

func (m *Counter) Push(x any) {
	r, ok := x.(rune)
	if !ok {
		return
	}

	if _, present := m.counts[r]; !present {
		m.values = append(m.values, r)
	}
	m.counts[r]++
}

func (m *Counter) Pop() any {	
	val := m.values[len(m.values)-1]

	m.counts[val]--

	if m.counts[val] == 0 {
		m.values = m.values[:len(m.values)-1]
	}

	return val
}

func NewCounter() *Counter {
	return &Counter{
		counts:   make(map[rune]int),
		values:   make([]rune, 0),
		lastRune: 'r',
	}
}

// ^
type Solution struct{}

func (s *Solution) count(rdr *strings.Reader) int {
	ptr := 0
	prevRune := 'r'

	for {
		r, _, err := rdr.ReadRune()

		if err != nil {
			break
		}

		ptr += distance(prevRune, r)
		prevRune = r
	}

	return ptr
}

func (s *Solution) PartOne(reader io.Reader) string {
	rdr := reader.(*strings.Reader)
	return fmt.Sprintf("%d", s.count(rdr))
}

func (s *Solution) PartTwo(reader io.Reader) string {
	rdr := reader.(*strings.Reader)
	counter := NewCounter()

	for {
		r, _, err := rdr.ReadRune()

		if err != nil {
			break
		}

		counter.Push(r)
	}

	str := []rune{}

	heap.Init(counter)

	for counter.Len() > 0 {
		val := heap.Pop(counter).(rune)
		str = append(str, val)
		counter.lastRune = val

		heap.Fix(counter, len(counter.values)-1)
	}

    traveled := s.count(strings.NewReader(string(str)))

	return fmt.Sprintf("%d", traveled)
}
