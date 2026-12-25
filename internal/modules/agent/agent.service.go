// internal/modules/agent/agent.service.go
func (s *Service) Run(ctx context.Context, userID, query string) (string, error) {
  
    hits, _ := s.ragStore.Retrieve(ctx, query, rag.WithTopK(3))
    contextText := buildContext(hits)
    

    agent := llmagent.New("restaurant-assistant",
        llmagent.WithModel(s.llm),
        llmagent.WithTools([]tool.Tool{
            OrderStatusTool(s.db),
            InventoryCheckTool(s.db),
            MenuSearchTool(s.db),
        }),
        llmagent.WithInstruction(fmt.Sprintf(
            "You are a restaurant assistant. Use the context below to answer.\n\nContext:\n%s", contextText)),
    )
    

    runner := runner.NewRunner("restaurant-ai", agent)
    events, _ := runner.Run(ctx, userID, model.NewUserMessage(query))
    
    var answer string
    for ev := range events {
        if ev.Object == "chat.completion.chunk" {
            answer += ev.Response.Choices[0].Delta.Content
        }
    }
    return answer, nil
}