package tradingenginee
type Order struct{
	ID string
	UserId string
	Buy bool // if true its a buy order else it is a sell order
	Price float64
	Quantity float64 // partial share or currency.
	Timestamp int64
}

