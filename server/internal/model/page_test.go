package model

import "testing"

func TestNormalizePage(t *testing.T) {
	cases := []struct {
		name               string
		page, pageSize     int
		wantPage, wantSize int
	}{
		{"zero values use defaults", 0, 0, 1, 20},
		{"negative values use defaults", -1, -5, 1, 20},
		{"valid bounds stay unchanged", 2, 100, 2, 100},
		{"page size above max is capped", 3, 101, 3, 100},
		{"page size zero defaults", 0, 50, 1, 50},
		{"page size above max with page zero", 0, 200, 1, 100},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			gotPage, gotSize := NormalizePage(c.page, c.pageSize)
			if gotPage != c.wantPage || gotSize != c.wantSize {
				t.Fatalf("NormalizePage(%d, %d) = (%d, %d), want (%d, %d)", c.page, c.pageSize, gotPage, gotSize, c.wantPage, c.wantSize)
			}
		})
	}
}
