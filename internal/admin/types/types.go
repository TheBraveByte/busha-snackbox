package types

type CreateCustomerRequest struct {
	Email string `json:"email"`
	Name  string `json:"name"`
}

type UpdateCustomerRequest struct {
	Name string `json:"name,omitempty"`
}

type DashboardStats struct {
	TotalCustomers int    `json:"total_customers"`
	TotalOrders    int    `json:"total_orders"`
	Revenue        int64  `json:"revenue"`
	Currency       string `json:"currency"`
}
