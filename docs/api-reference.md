# API Reference

## Service: CoffeeApp

### GetMenu
**Type:** Server streaming  
**Request:** `MenuRequest` — optional `category` filter  
**Response:** stream of `Menu` messages

### PlaceOrder
**Type:** Unary  
**Request:** `Order` — `customer_name` and `items` (required)  
**Response:** `Receipt` — order ID and total

### GetOrderStatus
**Type:** Unary  
**Request:** `Receipt` — order ID  
**Response:** `OrderStatus` — status string and human-readable message

### CancelOrder
**Type:** Unary  
**Request:** `CancelOrderRequest` — order ID (required)  
**Response:** `CancelOrderResponse` — success bool and message

### ListOrders
**Type:** Unary  
**Request:** `ListOrdersRequest` — optional customer name filter, page size, page token  
**Response:** `ListOrdersResponse` — list of receipts and next page token
