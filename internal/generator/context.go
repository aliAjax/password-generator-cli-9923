package generator

import "context"

func (g *SecureGenerator) GenerateContext(ctx context.Context, length int) (string, error) {
	return g.Generate(length)
}

func (g *SecureGenerator) GenerateManyContext(ctx context.Context, length, count int) ([]string, error) {
	return g.GenerateMany(length, count)
}
