// internal/modules/agent/agent.tools.go

func OrderStatusTool(db *gorm.DB) tool.Tool {
    return function.NewFunctionTool(
        func(ctx context.Context, orderNumber string) (string, error) {
            var order models.Order
            if err := db.Where("order_number = ?", orderNumber).First(&order).Error; err != nil {
                return "", err
            }
            return fmt.Sprintf("Order %s status: %s, total: %d", 
                order.OrderNumber, order.Status, order.Total), nil
        },
        function.WithName("get_order_status"),
        function.WithDescription("Query order status by order number"),
    )
}


func InventoryCheckTool(db *gorm.DB) tool.Tool {
    return function.NewFunctionTool(
        func(ctx context.Context, ingredientName string) (string, error) {
            var item models.InventoryItem
           
        },
        function.WithName("check_inventory"),
        function.WithDescription("Check current stock level of an ingredient"),
    )
}