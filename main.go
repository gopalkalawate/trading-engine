package main

import tradingenginee "trading-enginee/models"




func main(){
	orderBook := tradingenginee.NewOrderBook()
	orderBook.AddOrderBook(&tradingenginee.Order{
		ID : "1",
		Buy : true,
		Price : 100,
		Quantity: 10,
	})

	orderBook.AddOrderBook(&tradingenginee.Order{
		ID : "2",
		Buy : false,
		Price : 100,
		Quantity: 10,
	})
}



