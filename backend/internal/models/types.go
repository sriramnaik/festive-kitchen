package models

type Recipe struct {
	PK            string         `json:"-" dynamodbav:"PK"`
	SK            string         `json:"sk" dynamodbav:"SK"`
	ID            string         `json:"id" dynamodbav:"id"`
	Name          string         `json:"name" dynamodbav:"name"`
	BakeMinutes   int            `json:"bake_minutes" dynamodbav:"bake_minutes"`
	UnitsPerBatch int            `json:"units_per_batch" dynamodbav:"units_per_batch"`
	Ingredients   map[string]int `json:"ingredients" dynamodbav:"ingredients"` // grams per unit
}

type Slot struct {
	PK              string `json:"-" dynamodbav:"PK"`
	SK              string `json:"sk" dynamodbav:"SK"`
	Label           string `json:"label" dynamodbav:"label"`
	DeadlineUnix    int64  `json:"deadline_unix" dynamodbav:"deadline_unix"`
	MaxUnits        int    `json:"max_units" dynamodbav:"max_units"`
	BookedUnits     int    `json:"booked_units" dynamodbav:"booked_units"`
	MaxOvenMinutes  int    `json:"max_oven_minutes" dynamodbav:"max_oven_minutes"`
	UsedOvenMinutes int    `json:"used_oven_minutes" dynamodbav:"used_oven_minutes"`
	Version         int    `json:"version" dynamodbav:"version"`
}

type OrderItem struct {
	RecipeID string `json:"recipe_id" dynamodbav:"recipe_id"`
	Qty      int    `json:"qty" dynamodbav:"qty"`
}

type Order struct {
	PK            string      `json:"-" dynamodbav:"PK"`
	SK            string      `json:"sk" dynamodbav:"SK"`
	OrderID       string      `json:"order_id" dynamodbav:"order_id"`
	CustomerName  string      `json:"customer_name" dynamodbav:"customer_name"`
	CustomerEmail string      `json:"customer_email" dynamodbav:"customer_email"`
	SlotSK        string      `json:"slot_sk" dynamodbav:"slot_sk"`
	Items         []OrderItem `json:"items" dynamodbav:"items"`
	TotalUnits    int         `json:"total_units" dynamodbav:"total_units"`
	Status        string      `json:"status" dynamodbav:"status"` // "CONFIRMED" | "CANCELLED"
	CreatedAt     int64       `json:"created_at" dynamodbav:"created_at"`
}

type Batch struct {
	BatchID    int      `json:"batch_id"`
	RecipeID   string   `json:"recipe_id"`
	RecipeName string   `json:"recipe_name"`
	Qty        int      `json:"qty"`
	Capacity   int      `json:"capacity"`
	StartTime  string   `json:"start_time"`
	EndTime    string   `json:"end_time"`
	OrderIDs   []string `json:"order_ids"`
}

type ShoppingItem struct {
	Ingredient  string `json:"ingredient"`
	TotalAmount int    `json:"total_amount"` // in grams
}

type PlaceOrderRequest struct {
	CustomerName  string      `json:"customer_name"`
	CustomerEmail string      `json:"customer_email"`
	SlotSK        string      `json:"slot_sk"`
	Items         []OrderItem `json:"items"`
}

type SlotsResponse struct {
	Recipes []Recipe `json:"recipes"`
	Slots   []Slot   `json:"slots"`
}

type PlanResponse struct {
	Batches      []Batch        `json:"batches"`
	ShoppingList []ShoppingItem `json:"shopping_list"`
	Orders       []Order        `json:"orders"`
	Slots        []Slot         `json:"slots"`
}

type RushSimRequest struct {
	SlotSK           string `json:"slot_sk"`
	ConcurrentOrders int    `json:"concurrent_orders"`
	UnitsPerOrder    int    `json:"units_per_order"`
}

type RushSimResponse struct {
	Attempted        int   `json:"attempted"`
	Confirmed        int   `json:"confirmed"`
	RejectedConflict int   `json:"rejected_conflict"`
	DurationMs       int64 `json:"duration_ms"`
}
