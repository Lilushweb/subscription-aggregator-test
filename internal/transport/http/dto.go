package http

// CreateSubscriptionRequest — тело запроса на создание подписки.
type CreateSubscriptionRequest struct {
	ServiceName string  `json:"service_name" example:"Yandex Plus"`
	Price       int     `json:"price" example:"400"`
	UserID      string  `json:"user_id" example:"60601fee-2bf1-4721-ae6f-7636e79a0cba"`
	StartDate   string  `json:"start_date" example:"07-2025"`
	EndDate     *string `json:"end_date,omitempty" example:"12-2025"`
}

// UpdateSubscriptionRequest — тело запроса на обновление подписки.
type UpdateSubscriptionRequest struct {
	ServiceName *string `json:"service_name,omitempty"`
	Price       *int    `json:"price,omitempty"`
	UserID      *string `json:"user_id,omitempty"`
	StartDate   *string `json:"start_date,omitempty"`
	EndDate     *string `json:"end_date,omitempty"`
}

// SubscriptionResponse — ответ с данными подписки.
type SubscriptionResponse struct {
	ID          int64   `json:"id"`
	UserID      string  `json:"user_id"`
	ServiceName string  `json:"service_name"`
	Price       int     `json:"price"`
	StartDate   string  `json:"start_date"`
	EndDate     *string `json:"end_date,omitempty"`
}

// ListSubscriptionsResponse — ответ со списком подписок.
type ListSubscriptionsResponse struct {
	Subscriptions []SubscriptionResponse `json:"subscriptions"`
	Total        int                     `json:"total"`
}

// TotalCostRequest — query-параметры для расчёта суммарной стоимости.
type TotalCostRequest struct {
	StartDate   string `json:"start_date"`   // MM-YYYY
	EndDate     string `json:"end_date"`     // MM-YYYY
	UserID      string `json:"user_id"`      // опционально
	ServiceName string `json:"service_name"` // опционально
}

// TotalCostResponse — ответ с суммарной стоимостью.
type TotalCostResponse struct {
	Total int `json:"total" example:"1200"`
}

// ListQuery — query для списка (limit, offset, user_id, service_name).
type ListQuery struct {
	Limit       int    `json:"limit"`
	Offset      int    `json:"offset"`
	UserID      string `json:"user_id"`
	ServiceName string `json:"service_name"`
}
