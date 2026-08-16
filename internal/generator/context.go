package generator

import "context"

func (g *SecureGenerator) GenerateContext(ctx context.Context, length int) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}

	password, err := g.Generate(length)
	if err != nil {
		return "", err
	}

	if err := ctx.Err(); err != nil {
		return "", err
	}
	return password, nil
}

func (g *SecureGenerator) GenerateManyContext(ctx context.Context, length, count int) ([]string, error) {
	passwords := make([]string, 0, count)
	for i := 0; i < count; i++ {
		password, err := g.GenerateContext(ctx, length)
		if err != nil {
			return nil, err
		}
		passwords = append(passwords, password)
	}
	return passwords, nil
}
