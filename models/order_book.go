package tradingenginee

import (
	"container/heap"
	"fmt"
)

type OrderBook struct{
	buyerHeap *BuyerHeap
	sellerHeap *SellerHeap
	orderNumber int64
}

func NewOrderBook() * OrderBook{
	return &OrderBook{
		buyerHeap: NewBuyerHeap(),
		sellerHeap: NewSellerHeap(),
	}
}

func (ob *OrderBook) AddOrderBook(o *Order){
	ob.orderNumber++
	o.Timestamp = ob.orderNumber
	if(o.Buy){
		heap.Push(ob.buyerHeap, o)
		fmt.Println("Buyer heap length:", ob.buyerHeap.Len())

	} else {
		heap.Push(ob.sellerHeap,o)
		fmt.Println("Buyer heap length:", ob.sellerHeap.Len())

	}
	ob.match()
}

func (ob *OrderBook) match() {

	for ob.buyerHeap.Len() > 0 && ob.sellerHeap.Len() > 0 {

		bestBuy := (*ob.buyerHeap)[0]
		bestSell := (*ob.sellerHeap)[0]

		if bestBuy.Price < bestSell.Price {
			break
		}
		buyOrder := heap.Pop(ob.buyerHeap).(*Order)
		sellOrder := heap.Pop(ob.sellerHeap).(*Order)

		tradeQty := min(buyOrder.Quantity, sellOrder.Quantity)

		buyOrder.Quantity -= tradeQty
		sellOrder.Quantity -= tradeQty

		if buyOrder.Quantity > 0 {
			heap.Push(ob.buyerHeap, buyOrder)
		}

		if sellOrder.Quantity > 0 {
			heap.Push(ob.sellerHeap, sellOrder)
		}
	

		fmt.Println("Trade executed at price:", sellOrder.Price, "Quantity:", tradeQty)
	}
}
