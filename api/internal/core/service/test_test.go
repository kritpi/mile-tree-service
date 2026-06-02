package service

import (
	"context"
	"testing"
)

func TestServiceTestReturnsNil(t *testing.T) {
	svc := &service{}

	if err := svc.Test(context.Background()); err != nil {
		t.Fatalf("Test() error = %v, want nil", err)
	}
}
