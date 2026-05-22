package vector

import pkgvector "ai-sre-platform/pkg/vector"

func NewQdrantStore(baseURL string) *pkgvector.QdrantStore {
	return pkgvector.NewQdrantStore(baseURL)
}

func NewMemoryStore() *pkgvector.MemoryStore {
	return pkgvector.NewMemoryStore()
}
