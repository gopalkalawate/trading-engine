package tradingenginee
import "container/heap"
type BuyerHeap []*Order

func (h BuyerHeap) Len() int {
	return len(h)
}

// higher price first 
// if same price , lesser timestamp first
func (h BuyerHeap) Less(i,j int) bool { // this is the comparator
	if(h[i].Price==h[j].Price){
		return h[i].Timestamp < h[j].Timestamp
	}
	return h[i].Price > h[j].Price
}

func (h BuyerHeap) Swap(i,j int){
	h[i] , h[j] = h[j] , h[i]
}

func (h *BuyerHeap) Push(x interface{}){
	*h = append(*h, x.(*Order)) // typecasting in golang
}

func (h *BuyerHeap) Pop() interface{} {
	oldHeap := *h
	n := len(oldHeap)
	item := oldHeap[n-1]
	*h = oldHeap[0:n-1] // shrink the size of heap
	return item
}

func NewBuyerHeap() *BuyerHeap{
	h := &BuyerHeap{}
	heap.Init(h)
	return h
}

