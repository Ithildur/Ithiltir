# 制作 Ithiltir 主题

[English](themes.md) · [变量与默认值](theme-variables.md) · [Frost 模板](../web/src/theme/starter) · [Operator 源码](../internal/theme/builtin/operator)

## 从模板开始

1. 在 Dash 站点打开 `/theme-studio`，无需管理员账号。选择 [Frost](../web/src/theme/starter/preview.png) 的半透明卡片或 [Operator](../internal/theme/builtin/operator/preview.png) 的紧凑状态栏。两份草稿独立保留，切换示例不会丢失修改。工作台里的 Operator 副本使用 `operator-custom`，避开内置 ID。可切换明暗模式，检查图表的加载、空数据和离线状态。
2. 在 `theme.json` 填写自己的 `id`、`name` 和 `version`。修改 `tokens.css` 和 `recipes.css`，逐个下载文件到同一目录。也可以直接复制仓库中的模板目录。工作台只在当前标签页编辑，关闭或刷新前请下载修改。
3. 把图片放入目录内的 `assets/`。用“打开文件”选择本地文件预览。草稿和图片不上传，预览不执行脚本。切换到“仪表盘”可用示例数据预览布局、筛选和详情交互。最终校验以打包命令为准。
4. 使用与目标站点同版本的 Dash 执行以下命令，然后在“系统设置 → 皮肤”上传并应用 ZIP。无需编译前端。

```sh
dash pack-theme -src ./frost -out ./frost.zip
```

同 ID 上传会替换已安装的包。若该主题已启用，上传成功后即生效。分发前请在测试站点检查移动端、键盘焦点、图表和告警状态。包内图片可公开访问。

## 用两个文件制作列表主题

新建 `tide/` 目录。把下列内容分别保存为 `theme.json` 和 `tokens.css`。Tide 使用紧凑摘要、节点列表和侧边抽屉，管理后台沿用默认布局。

```json
{
  "format_version": 2,
  "id": "tide",
  "name": "Tide",
  "version": "1.0.0",
  "layout": {
    "dashboard": {
      "summary": "strip",
      "nodes": {
        "view": "list",
        "details": "drawer"
      }
    }
  }
}
```

```css
:root {
  --theme-page-bg: #eef6f6;
  --theme-fg-accent: #036b70;
}
:root.dark {
  --theme-page-bg: #101d24;
  --theme-fg-accent: #65dcd2;
}
```

在 `tide/` 的上级目录运行打包命令。

```sh
dash pack-theme -src ./tide -out ./tide.zip
```

可在工作台同时打开这两个源文件，切到“仪表盘”，点击节点详情检查抽屉。若要在列表内展开，将 `drawer` 换成 `expand`。若已安装的页面仍显示卡片，检查“节点布局”中是否保存了个人偏好。

## 布局参考

ZIP 根目录必须直接包含 `theme.json` 和非空的 `tokens.css`。可选文件为 `recipes.css`、`preview.png`、UTF-8 的 `README.md` 及 `assets/` 下的图片。

管理后台支持点击缩略图查看大图。复制示例目录后，请用自己主题的仪表盘截图替换 `preview.png`，或删除它。截图中请使用示例数据。

`name`、`version`、`author`、`description` 的长度上限分别是 128、64、128、2000 个 Unicode 字符。文本字段不得包含控制字符，未知字段会被拒绝。`format_version` 是包格式，`version` 是作者维护的主题版本。ID 必须匹配 `[a-z0-9][a-z0-9_-]{0,63}`，不能使用 `default` 或内置主题 ID。可选字段为 `author` 和 `description`。

`layout` 必填。只改样式时，写 `"layout": {}` 即可沿用默认布局。要把卡片翻转改成原地展开，写 `"layout": {"dashboard": {"nodes": {"details": "expand"}}}`。下表省略 `layout.` 前缀，未指定的字段采用默认值。

| 字段 | 可选值 | 默认值 |
| --- | --- | --- |
| `admin.navigation` | `sidebar`, `topbar` | `sidebar` |
| `admin.frame` | `layered`, `flat` | `layered` |
| `dashboard.navigation` | `topbar`, `floating`, `sidebar` | `topbar` |
| `dashboard.width` | `contained`, `fluid` | `contained` |
| `dashboard.summary` | `cards`, `strip`, `hidden` | `cards` |
| `dashboard.density` | `comfortable`, `compact` | `comfortable` |
| `dashboard.nodes.view` | `grid`, `list`, `table` | `grid` |
| `dashboard.nodes.details` | `flip`, `expand`, `drawer`, `modal`, `page` | 网格 `flip`, 其他 `expand` |
| `dashboard.nodes.metrics` | `ring`, `bar`, `number`, `trend` | 网格 `ring`, 其他 `bar` |

- `dashboard.regions` 按数组顺序排列页面，必须有 `nodes`。省略 `summary` 可隐藏摘要。加入 `group-filter` 可单独摆放分组筛选。默认随摘要显示，隐藏摘要时移至节点上方。
- `dashboard.nodes.regions` 按顺序控制卡片内容、列表字段和表格列，必须有 `identity`。可省略其他区域。默认页面顺序为 `summary`、`nodes`，节点内容顺序为 `identity`、`metrics`、`network`、`load`、`uptime`、`actions`。未知区域、重复区域以及在非网格中指定 `flip` 都会导致打包失败。
- `page` 使用 `/?node=<id>` 显示当前可见的节点。`trend` 只记录组件挂载期间最近 24 次不同时间的采样。刷新页面或重新挂载后重新开始。
- 在 `recipes.css` 用 `--dashboard-max-width` 调整 `contained` 宽度。窄屏下侧栏收为顶栏，表格按节点分行。
- 访客可以在桌面顶栏的“节点布局”或手机设置中单独覆盖视图和详情方式。选择“跟随主题”恢复对应默认值。工作台始终预览主题本身。

## 样式与资源

两个 CSS 文件只接受 `:root` 和 `:root.dark` 中的自定义属性。前者同时作用于两种模式，后者只覆盖深色差异。省略的变量沿用应用默认值。

`tokens.css` 管理颜色、字体、圆角、阴影、模糊和背景。私有中间变量使用 `--local-*`。例如将 `assets/sky.webp` 用作背景。

```css
:root {
  --theme-page-image: theme-asset("sky.webp");
  --radius-panel: 16px;
  --theme-fg-accent: #036b70;
}
:root.dark {
  --theme-fg-accent: #65dcd2;
}
```

`recipes.css` 只接受[变量表](theme-variables.md#recipescss)列出的组件属性。可分别调整按钮、输入框、卡片、弹窗、表格、菜单和页面。变量值使用对应 CSS 属性的语法。

```css
:root {
  --card-bg: rgb(255 255 255 / 80%);
  --card-radius: var(--radius-panel);
  --card-backdrop: blur(16px);
  --input-focus: var(--theme-fg-accent);
}
:root.dark {
  --card-bg: rgb(16 31 41 / 85%);
}
```

- 支持 `var()`、颜色、渐变、数学和滤镜函数，完整清单见 [allowedFunction](../internal/theme/css.go)。不接受普通属性、任意选择器、`@import`、`!important`、`url()`、远程地址或脚本。
- 图片仅支持 PNG、JPEG、WebP。文件名匹配 `[a-z0-9][a-z0-9_-]{0,95}\.(png|jpg|jpeg|webp)`，每张不超过 5 MiB，宽高各不超过 4096 像素。禁止子目录、符号链接和重复路径。预览图须为 PNG，宽高限制相同。
- ZIP 最多 32 个条目，压缩包不超过 20 MiB，解压后总量不超过 50 MiB，单文件不超过 20 MiB。清单上限 64 KiB，说明文件上限 256 KiB。每个 CSS 文件上限 1 MiB、1024 条声明。属性名最长 128 字节，值最长 4096 个 Unicode 字符。

## 升级与恢复

只支持 v2。旧清单将 `skin` 改为 `layout`，其中的 `admin.shell` 改为 `admin.navigation`。v1 包还需添加 `"format_version": 2`，去掉选择器上的 `[data-theme=…]`，把组件变量移至 `recipes.css`。用原 ID 重新打包上传。未迁移的已选主题会显示为损坏，页面回退到默认主题。服务不会自动删除旧文件。

管理员可在“系统设置 → 皮肤 → 自定义 CSS”单独保存和启用全站 CSS。该配置与皮肤包相互独立，切换皮肤后继续生效。可以使用 `.ui-card`、`.ui-button-primary`、`.ui-input`、`.ui-modal`、`.ui-table`、`[data-page="dashboard"]`、`[data-slot="summary"]` 和 `[data-slot="server-grid"]`。任意 DOM 层级和 Tailwind 类名可能随版本变化。

**仅启用可信 CSS。** 全站 CSS 对访客公开，可能加载外部图片或隐藏登录和管理控件。若页面无法操作，直接打开 `/admin?tab=system&system_tab=themes&safe-theme=1`，关闭自定义 CSS 或切换主题，保存后退出恢复模式。

维护者修改默认样式或组件变量后，在仓库根目录运行 `node scripts/theme-reference.mjs` 同步变量表与服务端组件属性清单。使用 `--check` 检查两者是否同步。
