package models

const (
	OrderStatusPending    = "pending"
	OrderStatusConfirmed  = "confirmed"
	OrderStatusPreparing  = "preparing"
	OrderStatusReady      = "ready"
	OrderStatusServed     = "served"
	OrderStatusCompleted  = "completed"
	OrderStatusCancelled  = "cancelled"

	OrderTypeDineIn   = "dine_in"
	OrderTypeTakeaway = "takeaway"
	OrderTypeDelivery = "delivery"

	ReservationStatusPending   = "pending"
	ReservationStatusConfirmed = "confirmed"
	ReservationStatusCancelled = "cancelled"
	ReservationStatusCompleted = "completed"

	TableStatusAvailable = "available"
	TableStatusOccupied  = "occupied"
	TableStatusReserved  = "reserved"

	PaymentStatusPending   = "pending"
	PaymentStatusCompleted = "completed"
	PaymentStatusFailed    = "failed"
	PaymentStatusRefunded  = "refunded"

	PaymentMethodCash   = "cash"
	PaymentMethodCard   = "card"
	PaymentMethodMobile = "mobile"

	StockMovementPurchase        = "PURCHASE"
	StockMovementSaleConsumption = "SALE_CONSUMPTION"
	StockMovementAdjustmentIn    = "ADJUSTMENT_IN"
	StockMovementAdjustmentOut   = "ADJUSTMENT_OUT"
	StockMovementReturn          = "RETURN"
	StockMovementWaste           = "WASTE"
	StockMovementTransferIn      = "TRANSFER_IN"
	StockMovementTransferOut     = "TRANSFER_OUT"
)