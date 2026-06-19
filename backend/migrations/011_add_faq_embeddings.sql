-- Enable pgvector extension
CREATE EXTENSION IF NOT EXISTS vector;

-- Add embedding columns to FAQs
ALTER TABLE faqs ADD COLUMN IF NOT EXISTS embedding vector(768);
ALTER TABLE faqs ADD COLUMN IF NOT EXISTS embedding_model TEXT;
ALTER TABLE faqs ADD COLUMN IF NOT EXISTS embedding_dimensions INT;
ALTER TABLE faqs ADD COLUMN IF NOT EXISTS embedding_updated_at TIMESTAMPTZ;

-- Note: Index creation is commented out for initial deployment
-- Uncomment when FAQ count > 1000
-- CREATE INDEX IF NOT EXISTS faqs_embedding_idx ON faqs USING hnsw (embedding vector_cosine_ops);
