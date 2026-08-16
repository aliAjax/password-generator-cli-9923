package generator

import (
	"context"
	"errors"
	"testing"

	"passwordgenerator/internal/charset"
)

func TestGenerateContextHonorsCanceledContext(t *testing.T) {
	set, err := charset.Build(charset.BuildOptions{IncludeLower: true})
	if err != nil {
		t.Fatalf("charset.Build returned error: %v", err)
	}

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err = New(set).GenerateContext(ctx, 12)
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("expected context.Canceled, got %v", err)
	}
}
