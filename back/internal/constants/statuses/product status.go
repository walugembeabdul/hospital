package statuses

type ProductStatuses string

var (
	AvailableProduct  ProductStatuses = "in_stock"
	OutOfStockProduct ProductStatuses = "out_stock"
	ExpiredProduct    ProductStatuses = "expired"
)
