# Third-Party Notices

Clavis 使用或派生自以下第三方开源项目。各组件的版权与许可证声明如下，完整许可证文本见对应上游仓库、仓库内标注路径或已安装依赖包内附带的 LICENSE 文件。

## 框架与派生代码

| 组件 | 许可证 | 版权声明 | 使用方式 |
|---|---|---|---|
| [GoFrame](https://github.com/gogf/gf) v2 | MIT | Copyright (c) 2017 GoFrame Team https://goframe.org | `server/go.mod` 依赖引入，不复制源码 |
| [Vue Vben Admin](https://github.com/vbenjs/vue-vben-admin) v5.7.0 | MIT | Copyright (c) 2024-present, Vben | 代码裁剪并修改后位于 `web/`（基线提交 `63a38dce49ba109f61607994e21ba921d8e970e9`），上游许可证原文保留在 `web/LICENSE` |

> 注：基线 Vben v5.7.0 tag 不包含字体资源（其 `packages/@core/base/design/src/fonts/` 仅存在于上游 main 分支）；若未来升级引入字体等 OFL 资源，请在此补充声明与许可文本位置。

## Go 直接依赖

> 引入/移除依赖时，请在同一个提交中更新本表；以 `server/go.mod` 的 require 直接依赖为准，完整传递依赖见 `server/go.sum`。

| 组件 | 版本 | 许可证 | 版权声明 / 来源 |
|---|---|---|---|
| [GoFrame](https://github.com/gogf/gf) (`github.com/gogf/gf/v2`) | v2.10.7 | MIT | Copyright (c) 2017 GoFrame Team https://goframe.org |
| GoFrame MySQL 驱动 (`github.com/gogf/gf/contrib/drivers/mysql/v2`) | v2.10.7 | MIT | 同 GoFrame |
| GoFrame SQLite 驱动 (`github.com/gogf/gf/contrib/drivers/sqlite/v2`) | v2.10.7 | MIT | 同 GoFrame |
| GoFrame Redis 适配器 (`github.com/gogf/gf/contrib/nosql/redis/v2`) | v2.10.7 | MIT | 同 GoFrame |
| [golang-jwt/jwt](https://github.com/golang-jwt/jwt) (`github.com/golang-jwt/jwt/v5`) | v5.4.0 | MIT | 版权与许可证原文见上游 LICENSE |
| [golang.org/x/crypto](https://cs.opensource.google/go/x/crypto) (`golang.org/x/crypto`) | v0.38.0 | BSD-3-Clause | Copyright (c) 2009 The Go Authors；用于 bcrypt 密码哈希，许可证原文见上游 LICENSE |

## npm 直接依赖

> 引入/移除依赖时，请在同一个提交中更新本表；以工作区各 `package.json` 直接声明（依赖 + 开发依赖）为准。版本来自 `web/pnpm-lock.yaml` 锁定结果，完整传递依赖与许可证清单见 `web/pnpm-lock.yaml` 与 `node_modules` 中各包 LICENSE。
> 说明：`commitlint-plugin-function-rules` 为上游 Vben 基线自带的提交信息 lint 开发工具（GPL-3.0-or-later），不进入前端运行/构建产物；`zod-defaults` 上游未在 package.json 声明 license 字段，此处如实记录，升级或替换依赖时需复核。

| 组件（npm 包名） | 版本 | 许可证 | 使用范围 |
|---|---|---|---|
| @changesets/changelog-github | 0.7.0 | MIT | 开发工具 |
| @changesets/cli | 2.31.0 | MIT | 开发工具 |
| @changesets/git | 3.0.4 | MIT | 运行/构建依赖 |
| @clack/prompts | 1.4.0 | MIT | 运行/构建依赖 |
| @commitlint/cli | 21.0.1 | MIT | 运行/构建依赖 |
| @commitlint/config-conventional | 21.0.1 | MIT | 运行/构建依赖 |
| @ctrl/tinycolor | 4.2.0 | MIT | 运行/构建依赖 |
| @eslint-community/eslint-plugin-eslint-comments | 4.7.1 | MIT | 运行/构建依赖 |
| @eslint/js | 10.0.1 | MIT | 运行/构建依赖 |
| @iconify/json | 2.2.476 | MIT | 运行/构建依赖 |
| @iconify/tailwind4 | 1.2.3 | MIT | 运行/构建依赖 |
| @iconify/vue | 5.0.1 | MIT | 运行/构建依赖 |
| @intlify/core-base | 11.4.4 | MIT | 运行/构建依赖 |
| @intlify/unplugin-vue-i18n | 11.2.3 | MIT | 运行/构建依赖 |
| @jspm/generator | 2.15.0 | Apache-2.0 | 运行/构建依赖 |
| @manypkg/get-packages | 3.1.0 | MIT | 运行/构建依赖 |
| @pnpm/workspace.read-manifest | 1000.3.1 | MIT | 开发工具 |
| @stylistic/stylelint-plugin | 5.1.0 | MIT | 运行/构建依赖 |
| @tailwindcss/typography | 0.5.19 | MIT | 运行/构建依赖 |
| @tailwindcss/vite | 4.3.0 | MIT | 运行/构建依赖 |
| @tanstack/vue-store | 0.11.0 | MIT | 运行/构建依赖 |
| @tiptap/core | 3.23.5 | MIT | 运行/构建依赖 |
| @tiptap/extension-document | 3.23.5 | MIT | 运行/构建依赖 |
| @tiptap/extension-highlight | 3.23.5 | MIT | 运行/构建依赖 |
| @tiptap/extension-image | 3.23.5 | MIT | 运行/构建依赖 |
| @tiptap/extension-link | 3.23.5 | MIT | 运行/构建依赖 |
| @tiptap/extension-placeholder | 3.23.5 | MIT | 运行/构建依赖 |
| @tiptap/extension-text-align | 3.23.5 | MIT | 运行/构建依赖 |
| @tiptap/extension-text-style | 3.23.5 | MIT | 运行/构建依赖 |
| @tiptap/extension-underline | 3.23.5 | MIT | 运行/构建依赖 |
| @tiptap/pm | 3.23.5 | MIT | 运行/构建依赖 |
| @tiptap/starter-kit | 3.23.5 | MIT | 运行/构建依赖 |
| @tiptap/vue-3 | 3.23.5 | MIT | 运行/构建依赖 |
| @tsdown/css | 0.22.0 | MIT | 开发工具 |
| @types/archiver | 7.0.0 | MIT | 开发工具 |
| @types/html-minifier-terser | 7.0.2 | MIT | 开发工具 |
| @types/json-bigint | 1.0.4 | MIT | 开发工具 |
| @types/lodash.clonedeep | 4.5.9 | MIT | 开发工具 |
| @types/node | 25.9.1 | MIT | 开发工具 |
| @types/nprogress | 0.2.3 | MIT | 开发工具 |
| @types/qrcode | 1.5.6 | MIT | 开发工具 |
| @types/qs | 6.15.1 | MIT | 开发工具 |
| @types/sortablejs | 1.15.9 | MIT | 开发工具 |
| @typescript-eslint/eslint-plugin | 8.59.4 | MIT | 运行/构建依赖 |
| @typescript-eslint/parser | 8.59.4 | MIT | 运行/构建依赖 |
| @vee-validate/zod | 4.15.1 | MIT | 运行/构建依赖 |
| @vitejs/plugin-vue | 6.0.7 | MIT | 开发工具 |
| @vitejs/plugin-vue-jsx | 5.1.5 | MIT | 开发工具 |
| @vue/shared | 3.5.34 | MIT | 运行/构建依赖 |
| @vue/test-utils | 2.4.10 | MIT | 开发工具 |
| @vueuse/core | 14.3.0 | MIT | 运行/构建依赖 |
| @vueuse/integrations | 14.3.0 | MIT | 运行/构建依赖 |
| @vueuse/motion | 3.0.3 | MIT | 运行/构建依赖 |
| archiver | 7.0.1 | MIT | 运行/构建依赖 |
| axios | 1.16.1 | MIT | 运行/构建依赖 |
| axios-mock-adapter | 2.1.0 | MIT | 开发工具 |
| cac | 7.0.0 | MIT | 运行/构建依赖 |
| chalk | 5.6.2 | MIT | 运行/构建依赖 |
| cheerio | 1.2.0 | MIT | 运行/构建依赖 |
| circular-dependency-scanner | 3.0.1 | MIT | 运行/构建依赖 |
| class-variance-authority | 0.7.1 | Apache-2.0 | 运行/构建依赖 |
| clsx | 2.1.1 | MIT | 运行/构建依赖 |
| commitlint-plugin-function-rules | 5.0.1 | GPL-3.0-or-later | 运行/构建依赖 |
| consola | 3.4.2 | MIT | 运行/构建依赖 |
| cross-env | 10.1.0 | MIT | 开发工具 |
| cspell | 10.0.0 | MIT | 开发工具 |
| cz-git | 1.13.1 | MIT | 运行/构建依赖 |
| czg | 1.13.1 | MIT | 运行/构建依赖 |
| dayjs | 1.11.20 | MIT | 运行/构建依赖 |
| defu | 6.1.7 | MIT | 运行/构建依赖 |
| dotenv | 17.4.2 | BSD-2-Clause | 开发工具 |
| echarts | 6.1.0 | Apache-2.0 | 运行/构建依赖 |
| element-plus | 2.14.0 | MIT | 运行/构建依赖 |
| es-toolkit | 1.46.1 | MIT | 运行/构建依赖 |
| eslint | 10.4.0 | MIT | 运行/构建依赖 |
| eslint-plugin-better-tailwindcss | 4.5.0 | MIT | 运行/构建依赖 |
| eslint-plugin-command | 3.5.2 | MIT | 运行/构建依赖 |
| eslint-plugin-jsonc | 3.1.2 | MIT | 运行/构建依赖 |
| eslint-plugin-n | 18.0.1 | MIT | 运行/构建依赖 |
| eslint-plugin-perfectionist | 5.9.0 | MIT | 运行/构建依赖 |
| eslint-plugin-pnpm | 1.6.1 | MIT | 运行/构建依赖 |
| eslint-plugin-unicorn | 64.0.0 | MIT | 运行/构建依赖 |
| eslint-plugin-unused-imports | 4.4.1 | MIT | 运行/构建依赖 |
| eslint-plugin-vue | 10.9.1 | MIT | 运行/构建依赖 |
| eslint-plugin-yml | 3.3.2 | MIT | 运行/构建依赖 |
| execa | 9.6.1 | MIT | 运行/构建依赖 |
| find-up | 8.0.0 | MIT | 运行/构建依赖 |
| get-port | 7.2.0 | MIT | 运行/构建依赖 |
| globals | 17.6.0 | MIT | 运行/构建依赖 |
| happy-dom | 20.9.0 | MIT | 开发工具 |
| html-minifier-terser | 7.2.0 | MIT | 运行/构建依赖 |
| is-ci | 4.1.0 | MIT | 开发工具 |
| json-bigint | 1.0.0 | MIT | 运行/构建依赖 |
| knip | 6.14.1 | ISC | 运行/构建依赖 |
| lefthook | 2.1.8 | MIT | 开发工具 |
| lodash.clonedeep | 4.5.0 | MIT | 运行/构建依赖 |
| lucide-vue-next | 0.577.0 | ISC | 运行/构建依赖 |
| nitropack | 2.13.4 | MIT | 运行/构建依赖 |
| nprogress | 0.2.0 | MIT | 运行/构建依赖 |
| ora | 9.4.0 | MIT | 运行/构建依赖 |
| oxfmt | 0.51.0 | MIT | 运行/构建依赖 |
| oxlint | 1.66.0 | MIT | 运行/构建依赖 |
| oxlint-tsgolint | 0.23.0 | MIT | 开发工具 |
| pinia | 3.0.4 | MIT | 运行/构建依赖 |
| pinia-plugin-persistedstate | 4.7.1 | MIT | 运行/构建依赖 |
| pkg-types | 2.3.1 | MIT | 运行/构建依赖 |
| playwright | 1.60.0 | Apache-2.0 | 开发工具 |
| postcss | 8.5.15 | MIT | 开发工具 |
| postcss-html | 1.8.1 | MIT | 开发工具 |
| postcss-scss | 4.0.9 | MIT | 开发工具 |
| publint | 0.3.21 | MIT | 运行/构建依赖 |
| qrcode | 1.5.4 | MIT | 运行/构建依赖 |
| qs | 6.15.2 | BSD-3-Clause | 运行/构建依赖 |
| reka-ui | 2.9.7 | MIT | 运行/构建依赖 |
| resolve.exports | 2.0.3 | MIT | 运行/构建依赖 |
| rimraf | 6.1.3 | BlueOak-1.0.0 | 运行/构建依赖 |
| rolldown | 1.0.1 | MIT | 开发工具 |
| rollup-plugin-visualizer | 7.0.1 | MIT | 开发工具 |
| sass | 1.99.0 | MIT | 开发工具 |
| sass-embedded | 1.99.0 | MIT | 开发工具 |
| secure-ls | 2.0.0 | MIT | 运行/构建依赖 |
| sortablejs | 1.15.7 | MIT | 运行/构建依赖 |
| stylelint | 17.11.1 | MIT | 开发工具 |
| stylelint-config-recess-order | 7.7.0 | ISC | 运行/构建依赖 |
| stylelint-config-recommended | 18.0.0 | MIT | 开发工具 |
| stylelint-config-recommended-scss | 17.0.1 | MIT | 开发工具 |
| stylelint-config-recommended-vue | 1.6.1 | MIT | 开发工具 |
| stylelint-config-standard | 40.0.0 | MIT | 开发工具 |
| stylelint-order | 8.1.1 | MIT | 开发工具 |
| stylelint-scss | 7.1.1 | MIT | 运行/构建依赖 |
| tailwind-merge | 3.6.0 | MIT | 运行/构建依赖 |
| tailwindcss | 4.3.0 | MIT | 运行/构建依赖 |
| theme-colors | 0.1.0 | MIT | 运行/构建依赖 |
| tippy.js | 6.3.7 | MIT | 运行/构建依赖 |
| tsdown | 0.22.0 | MIT | 开发工具 |
| turbo | 2.9.14 | MIT | 开发工具 |
| tw-animate-css | 1.4.0 | MIT | 运行/构建依赖 |
| typescript | 6.0.3 | Apache-2.0 | 开发工具 |
| unplugin-dts | 1.0.1 | MIT | 开发工具 |
| unplugin-element-plus | 0.11.2 | MIT | 开发工具 |
| unplugin-vue | 7.2.0 | MIT | 开发工具 |
| vee-validate | 4.15.1 | MIT | 运行/构建依赖 |
| vite | 8.0.13 | MIT | 运行/构建依赖 |
| vite-plugin-compression | 0.5.1 | MIT | 开发工具 |
| vite-plugin-lazy-import | 1.0.7 | MIT | 开发工具 |
| vite-plugin-pwa | 1.3.0 | MIT | 运行/构建依赖 |
| vite-plugin-vue-devtools | 8.1.2 | MIT | 运行/构建依赖 |
| vitest | 4.1.7 | MIT | 开发工具 |
| vue | 3.5.34 | MIT | 运行/构建依赖 |
| vue-eslint-parser | 10.4.0 | MIT | 运行/构建依赖 |
| vue-i18n | 11.4.4 | MIT | 运行/构建依赖 |
| vue-json-pretty | 2.6.0 | MIT | 运行/构建依赖 |
| vue-router | 5.0.7 | MIT | 运行/构建依赖 |
| vue-tippy | 6.7.1 | MIT | 运行/构建依赖 |
| vue-tsc | 3.3.1 | MIT | 开发工具 |
| vxe-pc-ui | 4.14.16 | MIT | 运行/构建依赖 |
| vxe-table | 4.18.13 | MIT | 运行/构建依赖 |
| watermark-js-plus | 1.6.3 | MIT | 运行/构建依赖 |
| yaml-eslint-parser | 2.0.0 | MIT | 运行/构建依赖 |
| zod | 3.25.76 | MIT | 运行/构建依赖 |
| zod-defaults | 0.1.3 | 未声明（上游 package.json 无 license 字段） | 运行/构建依赖 |

## 维护规则

1. 依赖增删、Vben 升级时，同一提交更新本文件
2. `web/README.md` 记录上游 Vben 基线、裁剪与修改清单；`web/LICENSE` 与上游 Vben 许可证必须原样保留，不得覆盖或删除
3. 详细规则见 `docs/superpowers/specs/2027-01-01-clavis-design.md` §9
