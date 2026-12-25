module github.com/alive1258/restaurant-management-api

go 1.24

require (
    github.com/go-playground/validator/v10 v10.23.0
    github.com/golang-jwt/jwt/v5 v5.2.1
    github.com/google/uuid v1.6.0
    github.com/joho/godotenv v1.5.1
    github.com/labstack/echo/v4 v4.13.3
    github.com/stretchr/testify v1.10.0
    golang.org/x/crypto v0.31.0
    gorm.io/datatypes v1.2.5
    gorm.io/driver/postgres v1.5.11
    gorm.io/gorm v1.25.12
	// go.mod 新增
github.com/RumenDamyanov/go-chatbot v1.0.1
github.com/nostosx/agentx-contrib/pgvector // RAG 向量存储
trpc.group/trpc-go/trpc-agent-go // Agent 框架（可选）
)