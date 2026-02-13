package tradingenginee
import "container/heap"
type SellerHeap []*Order

func (h SellerHeap) Len() int {
	return len(h)
}

// lower price first 
// if same price , lesser timestamp first
func (h SellerHeap) Less(i,j int) bool { // this is the comparator
	if(h[i].Price==h[j].Price){
		return h[i].Timestamp < h[j].Timestamp
	}
	return h[i].Price < h[j].Price
}

func (h SellerHeap) Swap(i,j int){
	h[i] , h[j] = h[j] , h[i]
}

func (h *SellerHeap) Push(x interface{}){
	*h = append(*h, x.(*Order)) // typecasting in golang
}

func (h *SellerHeap) Pop() interface{} {
	oldHeap := *h
	n := len(oldHeap)
	item := oldHeap[n-1]
	*h = oldHeap[0:n-1] // shrink the size of heap
	return item
}

func NewSellerHeap() *SellerHeap{
	h := &SellerHeap{}
	heap.Init(h)
	return h
}

