# Third-Party Notices

Clavis 使用或派生自以下第三方开源项目。各组件的版权与许可证声明如下，完整许可证文本见对应上游仓库或仓库内标注路径。

## 框架与派生代码

| 组件 | 许可证 | 版权声明 | 使用方式 |
|---|---|---|---|
| [GoFrame](https://github.com/gogf/gf) v2 | MIT | Copyright (c) 2017 GoFrame Team https://goframe.org | `server/go.mod` 依赖引入，不复制源码 |
| [Vue Vben Admin](https://github.com/vbenjs/vue-vben-admin) v5.7.0 | MIT | Copyright (c) 2024-present, Vben | 代码裁剪并修改后位于 `web/`，上游许可证原文保留在 `web/LICENSE` |
| [Noto 字体](https://github.com/notofonts/arabic)（Vben 内置） | SIL OFL 1.1 | Copyright 2022 The Noto Project Authors | 随 `web/` 复制，许可证文本见 `web/packages/@core/base/design/src/fonts/OFL.txt` |

## Go 直接依赖

> 引入/移除依赖时，请在同一个提交中更新本表。

（当前阶段尚未引入，见 `server/go.mod`）

## npm 直接依赖

> 引入/移除依赖时，请在同一个提交中更新本表；可用 `pnpm licenses list` 辅助生成。

（当前阶段尚未引入，见 `web/apps/web-ele/package.json`）

## 维护规则

1. 依赖增删、Vben 升级时，同一提交更新本文件
2. `web/LICENSE` 与上游 Vben 许可证必须原样保留，不得覆盖或删除
3. 详细规则见 `docs/superpowers/specs/2027-01-01-clavis-design.md` §9
