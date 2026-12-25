// internal/modules/ai/ai.routes.go
func RegisterRoutes(g *echo.Group, db *gorm.DB, cfg *config.Config) {
    
    chatbot, _ := gochatbot.New(gochatbot.Config{
        Model: "openai",
        OpenAI: gochatbot.OpenAIConfig{APIKey: cfg.OpenAIKey},
    })
    adapter := adapters.NewEchoAdapter(chatbot)
    
    ai := g.Group("/ai")
    adapter.SetupRoutesWithPrefix(ai, "") // POST /api/v1/ai/chat
}