package seed

import (
	"context"
	"errors"
	"strings"
	"testing"
)

func TestRunOrderedAndStopsOnError(t *testing.T) {
	old := All
	defer func() { All = old }()

	var order []string
	All = []Module{
		{Name: "a", Seed: func(context.Context) error { order = append(order, "a"); return nil }},
		{Name: "b", Seed: func(context.Context) error { order = append(order, "b"); return errors.New("boom") }},
		{Name: "c", Seed: func(context.Context) error { order = append(order, "c"); return nil }},
	}
	err := Run(context.Background())
	if err == nil || !strings.Contains(err.Error(), "b") {
		t.Fatalf("Run() error = %v, want error containing module b", err)
	}
	if strings.Join(order, ",") != "a,b" {
		t.Fatalf("seed order = %v, want [a b]", order)
	}
}

func TestRunEmpty(t *testing.T) {
	old := All
	defer func() { All = old }()
	All = nil
	if err := Run(context.Background()); err != nil {
		t.Fatalf("Run() error = %v", err)
	}
}
