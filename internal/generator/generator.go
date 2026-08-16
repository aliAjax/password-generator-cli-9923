package generator

import (
	"crypto/rand"
	"fmt"
	"math/big"

	"passwordgenerator/internal/charset"
)

// PasswordGenerator is the interface used by the command layer.
type PasswordGenerator interface {
	Generate(length int) (string, error)
	GenerateMany(length, count int) ([]string, error)
}

// SecureGenerator generates passwords using crypto/rand.
type SecureGenerator struct {
	set charset.Set
}

func New(set charset.Set) *SecureGenerator {
	return &SecureGenerator{set: set}
}

func (g *SecureGenerator) Generate(length int) (string, error) {
	categories := g.set.Categories()
	if length < len(categories) {
		return "", fmt.Errorf(
			"length %d is too short to include all selected character classes",
			length,
		)
	}

	result := make([]byte, length)

	for i, category := range categories {
		pool := g.set.Pool(category)
		index, err := secureIntn(len(pool))
		if err != nil {
			return "", err
		}
		result[i] = pool[index]
	}

	combined := g.set.Combined()
	for i := len(categories); i < length; i++ {
		index, err := secureIntn(len(combined))
		if err != nil {
			return "", err
		}
		result[i] = combined[index]
	}

	for i := len(result) - 1; i > 0; i-- {
		j, err := secureIntn(i + 1)
		if err != nil {
			return "", err
		}
		result[i], result[j] = result[j], result[i]
	}

	return string(result), nil
}

func (g *SecureGenerator) GenerateMany(length, count int) ([]string, error) {
	passwords := make([]string, 0, count)
	for i := 0; i < count; i++ {
		password, err := g.Generate(length)
		if err != nil {
			return nil, err
		}
		passwords = append(passwords, password)
	}
	return deduplicatePasswords(passwords), nil
}

func secureIntn(n int) (int, error) {
	if n <= 0 {
		return 0, fmt.Errorf("secure random bound must be positive")
	}
	value, err := rand.Int(rand.Reader, big.NewInt(int64(n)))
	if err != nil {
		return 0, fmt.Errorf("read secure random value: %w", err)
	}
	return int(value.Int64()), nil
}
