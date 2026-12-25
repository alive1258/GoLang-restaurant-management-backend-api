// internal/modules/rag/rag.repository.go
import "github.com/nostosx/agentx-contrib/pgvector"

func NewVectorStore(db *sql.DB, embedder rag.Embedder) (*pgvector.Store, error) {
    opts := []pgvector.Option{
        pgvector.WithNamespace("restaurant-menu"), // 按分支隔离
        pgvector.WithEmbedder(embedder),
        pgvector.WithDimensions(1536),
    }
    pgvector.Migrate(ctx, db, opts...)
    return pgvector.Memory(db, opts...)
}