package auth

import (
	"testing"

	"github.com/chang110/clavis/internal/model"
)

func TestFirstMenuPath(t *testing.T) {
	cases := []struct {
		name    string
		records []*model.RouterRecord
		want    string
	}{
		{
			name: "nested relative child path",
			records: []*model.RouterRecord{{
				Name: "System", Path: "/system",
				Children: []*model.RouterRecord{{Name: "SystemUser", Path: "user", Component: "/system/user/index"}},
			}},
			want: "/system/user",
		},
		{
			name: "skip catalog without component and hidden page",
			records: []*model.RouterRecord{
				{Name: "Empty", Path: "/empty"},
				{Name: "Hidden", Path: "/hidden", Component: "/hidden/index", Meta: &model.RouterMeta{HideInMenu: true}},
				{Name: "Dashboard", Path: "/dashboard", Redirect: "/dashboard/index", Children: []*model.RouterRecord{{Name: "DashboardHome", Path: "index", Component: "/dashboard/index"}}},
			},
			want: "/dashboard/index",
		},
		{
			name: "absolute child path overrides parent",
			records: []*model.RouterRecord{{
				Name: "Example", Path: "/example",
				Children: []*model.RouterRecord{{Name: "ExampleArticle", Path: "/custom/article", Component: "/example/article/index"}},
			}},
			want: "/custom/article",
		},
		{
			name: "hidden catalog still exposes visible child",
			records: []*model.RouterRecord{{
				Name: "HiddenCatalog", Path: "/hidden", Meta: &model.RouterMeta{HideInMenu: true},
				Children: []*model.RouterRecord{{Name: "VisibleChild", Path: "child", Component: "/hidden/child"}},
			}},
			want: "/hidden/child",
		},
		{
			name:    "no accessible page",
			records: []*model.RouterRecord{{Name: "System", Path: "/system"}},
			want:    "",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := firstMenuPath(tc.records, ""); got != tc.want {
				t.Fatalf("firstMenuPath() = %q, want %q", got, tc.want)
			}
		})
	}
}
