package consts

import (
	"net/http"
	"testing"
)

func TestHTTPStatus(t *testing.T) {
	cases := []struct {
		code int
		want int
	}{
		{0, http.StatusOK},
		{10001, http.StatusOK},
		{40000, http.StatusBadRequest},
		{40100, http.StatusUnauthorized},
		{40300, http.StatusForbidden},
		{40400, http.StatusNotFound},
		{50000, http.StatusInternalServerError},
	}
	for _, c := range cases {
		if got := HTTPStatus(c.code); got != c.want {
			t.Errorf("HTTPStatus(%d) = %d, want %d", c.code, got, c.want)
		}
	}
}

func TestCodeBusiness(t *testing.T) {
	if CodeBusiness.Code() != 10000 {
		t.Fatalf("CodeBusiness.Code() = %d, want 10000", CodeBusiness.Code())
	}
	if got := HTTPStatus(CodeBusiness.Code()); got != http.StatusOK {
		t.Fatalf("HTTPStatus(CodeBusiness.Code()) = %d, want 200", got)
	}
}
