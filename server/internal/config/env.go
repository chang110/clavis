// 文件约定（详见 docs/configuration.md）：
//   - 职责：加载当前目录 .env（存在时，不覆盖已有进程环境变量），并把 GF_ 环境变量写入配置适配器，使其优先于 config.yaml。
//   - 命名：GF_ + 配置路径转大写、点号替换为下划线（如 database.default.link → GF_DATABASE_DEFAULT_LINK）。
//   - 只覆盖 config.yaml 已声明的叶子配置项；重复调用幂等。
//   - 禁止：不要在业务代码散落读取环境变量；新增配置项后同步 config.yaml、docs/configuration.md 与 .env.example。
package config

import (
	"bufio"
	"context"
	"os"
	"strings"

	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gcfg"
)

// ApplyEnvOverrides 应用 .env（若存在）与 GF_ 环境变量对当前配置的覆盖。
// 需在读取 database/server 等框架配置前调用；重复调用幂等。
func ApplyEnvOverrides(ctx context.Context) error {
	loadDotEnv(".env")
	data, err := g.Cfg().Data(ctx)
	if err != nil {
		return gerror.Wrap(err, "读取配置数据失败")
	}
	adapter, ok := g.Cfg().GetAdapter().(*gcfg.AdapterFile)
	if !ok {
		return nil
	}
	paths := make([]string, 0)
	collectLeafPaths(data, "", &paths)
	for _, path := range paths {
		envKey := "GF_" + strings.ToUpper(strings.ReplaceAll(path, ".", "_"))
		value, exists := os.LookupEnv(envKey)
		if !exists {
			continue
		}
		if err := adapter.Set(path, value); err != nil {
			return gerror.Wrapf(err, "环境变量 %s 覆盖配置 %s 失败", envKey, path)
		}
	}
	return nil
}

func collectLeafPaths(data map[string]any, prefix string, paths *[]string) {
	for key, value := range data {
		path := key
		if prefix != "" {
			path = prefix + "." + key
		}
		if nested, ok := value.(map[string]any); ok {
			collectLeafPaths(nested, path, paths)
			continue
		}
		*paths = append(*paths, path)
	}
}

// loadDotEnv 读取简单的 KEY=VALUE .env 文件；已存在于进程环境变量的键不覆盖。
func loadDotEnv(path string) {
	f, err := os.Open(path)
	if err != nil {
		return
	}
	defer f.Close()
	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		key, value, ok := strings.Cut(line, "=")
		if !ok {
			continue
		}
		key = strings.TrimSpace(key)
		value = strings.TrimSpace(value)
		if key == "" {
			continue
		}
		if len(value) >= 2 {
			if (value[0] == '"' && value[len(value)-1] == '"') || (value[0] == '\'' && value[len(value)-1] == '\'') {
				value = value[1 : len(value)-1]
			}
		}
		if _, exists := os.LookupEnv(key); !exists {
			_ = os.Setenv(key, value)
		}
	}
}
