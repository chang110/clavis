// 约定（详见 docs/database.md 与 docs/extension.md）：
//   - 职责：写入示例文章模块的三篇初始文章，由 db:init 在 system 种子之后调用。
//   - 该改哪里：示例文章标题/分类/正文在 seedExampleArticles 中维护；分类编码对应系统字典 article_category；
//     新增/调整种子文章只需修改清单，必须保持按 title 判重与幂等。
//   - 禁止事项：禁止写表结构；禁止依赖固定自增 ID；禁止删除或覆盖用户已修改的文章；
//     判重必须包含软删除行（Unscoped），避免已删除种子文章被重新插入。
//   - 相关文档：docs/database.md、docs/extension.md、docs/backend.md
package seed

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
)

type seedArticle struct {
	Title    string
	Category string
	Content  string
}

func seedExampleArticles() []seedArticle {
	return []seedArticle{
		{
			Title:    "Clavis 快速上手",
			Category: "tech",
			Content:  "欢迎使用 Clavis。本文介绍基础概念、目录结构与快速开始步骤，帮助你完成初始化配置并启动后端与前端开发服务。",
		},
		{
			Title:    "权限与菜单配置指南",
			Category: "product",
			Content:  "Clavis 使用菜单树与按钮权限码组织后台功能。本文说明如何通过系统菜单与角色管理配置权限，并同步接口访问范围。",
		},
		{
			Title:    "示例文章：记录你的想法",
			Category: "essay",
			Content:  "这是一篇示例文章。你可以在示例模块中体验文章列表、详情、创建、更新与删除流程，也可以将它替换为真实业务内容。",
		},
	}
}

// SeedExample 幂等写入三篇示例文章；按 title（含软删除行）判重，已存在则跳过。
func SeedExample(ctx context.Context) error {
	return g.DB().Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		now := gtime.Now()
		for _, article := range seedExampleArticles() {
			n, err := tx.Model("cl_example_article").Ctx(ctx).Unscoped().Where("title", article.Title).Count()
			if err != nil {
				return err
			}
			if n > 0 {
				continue
			}
			if _, err := tx.Model("cl_example_article").Ctx(ctx).Data(g.Map{
				"title":      article.Title,
				"category":   article.Category,
				"status":     1,
				"author":     "Clavis",
				"content":    article.Content,
				"created_at": now,
				"updated_at": now,
			}).Insert(); err != nil {
				return err
			}
		}
		return nil
	})
}
