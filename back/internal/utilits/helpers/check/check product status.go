package check

import "github.com/walugembeabdulkareem/hospital/internal/constants/statuses"

func IsValidProductStatus(status statuses.ProductStatuses) bool {
	switch status {
	case statuses.AvailableProduct, statuses.ExpiredProduct, statuses.OutOfStockProduct:
		return true
	default:
		return false

	}
}
