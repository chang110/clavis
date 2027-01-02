package sqlfs

import (
	"strings"
	"testing"
)

func TestGetDDL(t *testing.T) {
	for _, driver := range []string{"mysql", "sqlite"} {
		content, err := Get(driver)
		if err != nil {
			t.Fatalf("Get(%s) error = %v", driver, err)
		}
		text := string(content)
		if got := strings.Count(text, "CREATE TABLE IF NOT EXISTS"); got != 10 {
			t.Errorf("%s DDL tables = %d, want 10", driver, got)
		}
		if strings.Contains(strings.ToUpper(text), "INSERT INTO") {
			t.Errorf("%s DDL must not contain seed INSERT statements", driver)
		}
	}
	if _, err := Get("postgres"); err == nil {
		t.Fatal("Get(postgres) want error, got nil")
	}
}
