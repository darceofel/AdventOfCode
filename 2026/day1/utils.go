package day1

type IDsHeap struct {
	data  [][]int
	isMax bool
}

func (h IDsHeap) Len() int { return len(h.data) }
func (h IDsHeap) Less(i, j int) bool {
	if h.isMax {
		return (h.data[i][1] > h.data[j][1])
	}
	return (h.data[i][1] < h.data[j][1])
}

func (h IDsHeap) Swap(i, j int) { h.data[i], h.data[j] = h.data[j], h.data[i] }

func (h *IDsHeap) Push(x any) {
	h.data = append(h.data, x.([]int))
}

func (h *IDsHeap) Pop() any {
	n := len(h.data)
	x := h.data[n-1]
	h.data = h.data[:n-1]
	return x
}
