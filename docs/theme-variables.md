# Theme variables · 主题变量

[Author guide](themes.md) · [制作指南](themes_CN.md)

The dark column lists overrides only. `initial` keeps the component-specific fallback. Each row links to one consumer.

深色列仅列出差异。默认值 `initial` 让各组件保留自己的回退值。每行链接到一个使用位置。

## tokens.css

| Property · 属性 | Base · 基础 | Dark · 深色 | Used by · 使用位置 |
| --- | --- | --- | --- |
| `--radius-control` | `0.5rem` | — | [recipes.css](../web/src/theme/recipes.css) |
| `--radius-panel` | `0.75rem` | — | [surfaces.css](../web/src/theme/components/surfaces.css) |
| `--surface-blur` | `12px` | — | [surfaces.css](../web/src/theme/components/surfaces.css) |
| `--shadow-panel` | `0 1px 3px 0 rgb(0 0 0 / 0.1), 0 1px 2px -1px rgb(0 0 0 / 0.1)` | — | [recipes.css](../web/src/theme/recipes.css) |
| `--theme-page-image` | `none` | — | [recipes.css](../web/src/theme/recipes.css) |
| `--skin-font-sans` | `ui-sans-serif, system-ui, -apple-system, BlinkMacSystemFont, 'Segoe UI', 'PingFang SC', 'Hiragino Sans GB', 'Microsoft YaHei', 'Noto Sans CJK SC', 'Noto Sans', Arial, sans-serif, 'Apple Color Emoji', 'Segoe UI Emoji', 'Noto Color Emoji'` | — | [index.css](../web/src/index.css) |
| `--theme-fg-default` | `#1f2328` | `#e6edf3` | [App.tsx](../web/src/App.tsx) |
| `--theme-fg-muted` | `#656d76` | `#8b949e` | [ThemeCanvas.tsx](../web/src/components/ThemeCanvas.tsx) |
| `--theme-fg-subtle` | `#8c959f` | `#6e7681` | [AdminTopbar.tsx](../web/src/components/admin/AdminTopbar.tsx) |
| `--theme-fg-muted-alt` | `#8b949e` | — | [AlertChannelsPanel.tsx](../web/src/components/admin/alertManager/AlertChannelsPanel.tsx) |
| `--theme-bg-default` | `#ffffff` | `#0d1117` | [App.tsx](../web/src/App.tsx) |
| `--theme-bg-inset` | `#f6f8fa` | `#010409` | [AdminMobileMenu.tsx](../web/src/components/admin/AdminMobileMenu.tsx) |
| `--theme-bg-muted` | `#f6f8fa` | `#151b23` | [AdminSidebar.tsx](../web/src/components/admin/AdminSidebar.tsx) |
| `--theme-bg-inverse` | `#0f172a` | `#f5f5f5` | [AlertChannelsPanel.tsx](../web/src/components/admin/alertManager/AlertChannelsPanel.tsx) |
| `--theme-page-gradient-light-start` | `#ddf4ff` | — | [default.css](../web/src/theme/themes/default.css) |
| `--theme-page-bg` | `#f8fafc` | `#0d1117` | [App.tsx](../web/src/App.tsx) |
| `--theme-surface-overlay` | `rgb(255 255 255 / 0.9)` | `#010409` | [AdminMobileMenu.tsx](../web/src/components/admin/AdminMobileMenu.tsx) |
| `--theme-surface-summary` | `rgb(255 255 255 / 0.92)` | `#0d1117` | [surfaces.css](../web/src/theme/components/surfaces.css) |
| `--theme-surface-panel` | `#ffffff` | `#151b23` | [surfaces.css](../web/src/theme/components/surfaces.css) |
| `--theme-surface-control` | `rgb(255 255 255 / 0.7)` | `#0d1117` | [AdminSidebar.tsx](../web/src/components/admin/AdminSidebar.tsx) |
| `--theme-surface-control-strong` | `rgb(255 255 255 / 0.8)` | `#0d1117` | [AdminMobileMenu.tsx](../web/src/components/admin/AdminMobileMenu.tsx) |
| `--theme-surface-control-hover` | `#f1f5f9` | `#21262d` | [AdminSidebar.tsx](../web/src/components/admin/AdminSidebar.tsx) |
| `--theme-surface-inverse-hover` | `rgb(0 0 0 / 0.05)` | `rgb(255 255 255 / 0.1)` | [TopBannerStack.tsx](../web/src/components/ui/TopBannerStack.tsx) |
| `--theme-surface-row-hover` | `#f8fafc` | `#161b22` | [AlertChannelsPanel.tsx](../web/src/components/admin/alertManager/AlertChannelsPanel.tsx) |
| `--theme-surface-info` | `rgb(248 250 252 / 0.7)` | `#0d1117` | [AlertChannelModal.tsx](../web/src/components/admin/alertManager/AlertChannelModal.tsx) |
| `--theme-border-default` | `#d1d9e0` | `#30363d` | [App.tsx](../web/src/App.tsx) |
| `--theme-border-subtle` | `#e2e8f0` | `#30363d` | [App.tsx](../web/src/App.tsx) |
| `--theme-border-muted` | `#f1f5f9` | `#21262d` | [GroupManager.tsx](../web/src/components/admin/GroupManager.tsx) |
| `--theme-border-hover` | `#cbd5e1` | `#30363d` | [NodeSettingsModal.tsx](../web/src/components/admin/nodeManager/NodeSettingsModal.tsx) |
| `--theme-border-control` | `#94a3b8` | `#30363d` | [LoginPage.tsx](../web/src/pages/LoginPage.tsx) |
| `--theme-border-divider` | `rgb(226 232 240 / 0.8)` | `#30363d` | [DashboardLayout.tsx](../web/src/pages/dashboard/DashboardLayout.tsx) |
| `--theme-fg-strong` | `#0f172a` | `#f5f5f5` | [AdminMobileMenu.tsx](../web/src/components/admin/AdminMobileMenu.tsx) |
| `--theme-fg-on-emphasis` | `#ffffff` | — | [NodeFilterMenu.tsx](../web/src/components/admin/nodeManager/NodeFilterMenu.tsx) |
| `--theme-fg-inverse` | `#ffffff` | `#0d1117` | [AlertChannelsPanel.tsx](../web/src/components/admin/alertManager/AlertChannelsPanel.tsx) |
| `--theme-fg-action-muted` | `#94a3b8` | — | [AlertRuleTable.tsx](../web/src/components/admin/alertManager/AlertRuleTable.tsx) |
| `--theme-fg-control-muted` | `var(--theme-fg-muted)` | `#737373` | [MobileNodeCard.tsx](../web/src/components/admin/nodeManager/MobileNodeCard.tsx) |
| `--theme-fg-control-hover` | `var(--theme-fg-default)` | `#d4d4d4` | [GroupManager.tsx](../web/src/components/admin/GroupManager.tsx) |
| `--theme-fg-footer` | `var(--theme-fg-muted)` | `#525252` | [LoginPage.tsx](../web/src/pages/LoginPage.tsx) |
| `--theme-fg-neutral` | `var(--theme-fg-muted)` | `#a3a3a3` | [AdminMobileMenu.tsx](../web/src/components/admin/AdminMobileMenu.tsx) |
| `--theme-fg-accent` | `#0969da` | `#4493f8` | [ThemeCanvas.tsx](../web/src/components/ThemeCanvas.tsx) |
| `--theme-fg-info` | `#3b82f6` | — | [NetworkRow.tsx](../web/src/components/dashboard/NetworkRow.tsx) |
| `--theme-bg-accent-emphasis` | `#0969da` | `#1f6feb` | [ServerTimeCard.tsx](../web/src/components/admin/ServerTimeCard.tsx) |
| `--theme-bg-accent-muted` | `#ddf4ff` | `rgba(56, 139, 253, 0.1)` | [AdminSidebar.tsx](../web/src/components/admin/AdminSidebar.tsx) |
| `--theme-fg-interactive` | `#0969da` | `#4493f8` | [GroupManager.tsx](../web/src/components/admin/GroupManager.tsx) |
| `--theme-fg-interactive-hover` | `#0550ae` | `#79c0ff` | [AlertChannelsPanel.tsx](../web/src/components/admin/alertManager/AlertChannelsPanel.tsx) |
| `--theme-fg-interactive-strong` | `#0550ae` | `#79c0ff` | [AlertChannelsPanel.tsx](../web/src/components/admin/alertManager/AlertChannelsPanel.tsx) |
| `--theme-fg-command` | `var(--theme-fg-default)` | `#19c560` | [NodeSettingsModal.tsx](../web/src/components/admin/nodeManager/NodeSettingsModal.tsx) |
| `--theme-bg-interactive-emphasis` | `#0969da` | `#1f6feb` | [LoginPage.tsx](../web/src/pages/LoginPage.tsx) |
| `--theme-bg-interactive-muted` | `#ddf4ff` | `rgb(56 139 253 / 0.1)` | [AdminMobileMenu.tsx](../web/src/components/admin/AdminMobileMenu.tsx) |
| `--theme-bg-interactive-soft` | `rgb(9 105 218 / 0.08)` | `rgb(56 139 253 / 0.14)` | [AdminMobileMenu.tsx](../web/src/components/admin/AdminMobileMenu.tsx) |
| `--theme-bg-interactive-hover` | `rgb(9 105 218 / 0.12)` | `rgb(56 139 253 / 0.18)` | [AlertChannelsPanel.tsx](../web/src/components/admin/alertManager/AlertChannelsPanel.tsx) |
| `--theme-border-interactive-muted` | `rgb(84 174 255 / 0.4)` | `rgb(56 139 253 / 0.32)` | [AlertChannelsPanel.tsx](../web/src/components/admin/alertManager/AlertChannelsPanel.tsx) |
| `--theme-border-interactive-hover` | `rgb(9 105 218 / 0.4)` | `rgb(56 139 253 / 0.56)` | [MobileNodeCard.tsx](../web/src/components/admin/nodeManager/MobileNodeCard.tsx) |
| `--theme-shadow-interactive` | `rgb(9 105 218 / 0.18)` | `rgb(56 139 253 / 0.18)` | [GroupManager.tsx](../web/src/components/admin/GroupManager.tsx) |
| `--theme-bg-success-emphasis` | `#1f883d` | `#238636` | [DashboardLayout.tsx](../web/src/pages/dashboard/DashboardLayout.tsx) |
| `--theme-bg-success-accent` | `#059669` | — | [TopBannerStack.tsx](../web/src/components/ui/TopBannerStack.tsx) |
| `--theme-bg-success-translucent` | `rgb(16 185 129 / 0.65)` | — | [TopBannerStack.tsx](../web/src/components/ui/TopBannerStack.tsx) |
| `--theme-fg-success` | `#1a7f37` | `#3fb950` | [NodeSettingsModal.tsx](../web/src/components/admin/nodeManager/NodeSettingsModal.tsx) |
| `--theme-fg-success-muted` | `#10b981` | `#34d399` | [useTelegramMtprotoLogin.ts](../web/src/components/admin/alertManager/hooks/useTelegramMtprotoLogin.ts) |
| `--theme-fg-success-soft` | `#34d399` | — | [useTelegramMtprotoLogin.ts](../web/src/components/admin/alertManager/hooks/useTelegramMtprotoLogin.ts) |
| `--theme-fg-success-strong` | `#059669` | `#34d399` | [useTelegramMtprotoLogin.ts](../web/src/components/admin/alertManager/hooks/useTelegramMtprotoLogin.ts) |
| `--theme-fg-success-on-muted` | `#047857` | `#6ee7b7` | [themeManagerModel.ts](../web/src/components/admin/systemManager/themeManagerModel.ts) |
| `--theme-bg-success-muted` | `#ecfdf5` | `rgb(6 78 59 / 0.3)` | [themeManagerModel.ts](../web/src/components/admin/systemManager/themeManagerModel.ts) |
| `--theme-bg-success-subtle` | `#d1fae5` | `rgb(16 185 129 / 0.2)` | [Badge.tsx](../web/src/components/ui/Badge.tsx) |
| `--theme-border-success-muted` | `#a7f3d0` | `rgb(6 95 70 / 0.4)` | [themeManagerModel.ts](../web/src/components/admin/systemManager/themeManagerModel.ts) |
| `--theme-bg-danger-emphasis` | `#cf222e` | `#da3633` | [AdminMobileMenu.tsx](../web/src/components/admin/AdminMobileMenu.tsx) |
| `--theme-bg-danger-translucent` | `rgb(244 63 94 / 0.65)` | — | [TopBannerStack.tsx](../web/src/components/ui/TopBannerStack.tsx) |
| `--theme-fg-danger` | `#e11d48` | `#fb7185` | [App.tsx](../web/src/App.tsx) |
| `--theme-fg-danger-muted` | `#f43f5e` | `#fb7185` | [GroupManager.tsx](../web/src/components/admin/GroupManager.tsx) |
| `--theme-fg-danger-soft` | `#fb7185` | `#fda4af` | [AlertChannelsPanel.tsx](../web/src/components/admin/alertManager/AlertChannelsPanel.tsx) |
| `--theme-bg-danger-muted` | `#fff1f2` | `rgb(136 19 55 / 0.2)` | [AdminSidebar.tsx](../web/src/components/admin/AdminSidebar.tsx) |
| `--theme-bg-danger-subtle` | `#ffe4e6` | `rgb(244 63 94 / 0.2)` | [AdminMobileMenu.tsx](../web/src/components/admin/AdminMobileMenu.tsx) |
| `--theme-bg-danger-soft` | `rgb(244 63 94 / 0.1)` | — | [AdminMobileMenu.tsx](../web/src/components/admin/AdminMobileMenu.tsx) |
| `--theme-border-danger-muted` | `#fecdd3` | `rgb(136 19 55 / 0.4)` | [MobileNodeCard.tsx](../web/src/components/admin/nodeManager/MobileNodeCard.tsx) |
| `--theme-border-danger-hover` | `#fecdd3` | `rgb(136 19 55 / 0.4)` | [AdminTopbar.tsx](../web/src/components/admin/AdminTopbar.tsx) |
| `--theme-bg-button-danger-hover` | `#cf222e` | `#b62324` | [recipes.css](../web/src/theme/recipes.css) |
| `--theme-bg-button-danger-active` | `#a40e26` | `#da3633` | [recipes.css](../web/src/theme/recipes.css) |
| `--theme-bg-button-secondary-active` | `#ebecf0` | `#21262d` | [recipes.css](../web/src/theme/recipes.css) |
| `--theme-fg-warning` | `#d97706` | `#fbbf24` | [useTelegramMtprotoLogin.ts](../web/src/components/admin/alertManager/hooks/useTelegramMtprotoLogin.ts) |
| `--theme-bg-warning-accent` | `#d97706` | — | [TopBannerStack.tsx](../web/src/components/ui/TopBannerStack.tsx) |
| `--theme-bg-warning-translucent` | `rgb(245 158 11 / 0.65)` | — | [TopBannerStack.tsx](../web/src/components/ui/TopBannerStack.tsx) |
| `--theme-fg-warning-muted` | `#f59e0b` | `#fbbf24` | [NetworkRow.tsx](../web/src/components/dashboard/NetworkRow.tsx) |
| `--theme-fg-warning-strong` | `#b45309` | `#fcd34d` | [MobileNodeCard.tsx](../web/src/components/admin/nodeManager/MobileNodeCard.tsx) |
| `--theme-fg-warning-on-muted` | `#78350f` | `#fef3c7` | [AlertChannelModal.tsx](../web/src/components/admin/alertManager/AlertChannelModal.tsx) |
| `--theme-bg-warning-muted` | `#fffbeb` | `rgb(120 53 15 / 0.2)` | [AlertChannelModal.tsx](../web/src/components/admin/alertManager/AlertChannelModal.tsx) |
| `--theme-bg-warning-subtle` | `#fef3c7` | `rgb(245 158 11 / 0.12)` | [Badge.tsx](../web/src/components/ui/Badge.tsx) |
| `--theme-bg-warning-soft` | `rgb(245 158 11 / 0.1)` | — | [AlertChannelModal.tsx](../web/src/components/admin/alertManager/AlertChannelModal.tsx) |
| `--theme-border-warning-muted` | `#fde68a` | `rgb(245 158 11 / 0.3)` | [AlertChannelModal.tsx](../web/src/components/admin/alertManager/AlertChannelModal.tsx) |
| `--theme-border-warning-soft` | `rgb(245 158 11 / 0.3)` | — | [AlertChannelModal.tsx](../web/src/components/admin/alertManager/AlertChannelModal.tsx) |
| `--theme-border-underline-nav-active` | `#fd8c73` | `#f78166` | [AdminSectionTabs.tsx](../web/src/components/admin/AdminSectionTabs.tsx) |
| `--theme-page-grid` | `rgba(0, 0, 0, 0.02)` | `rgba(255, 255, 255, 0.008)` | [default.css](../web/src/theme/themes/default.css) |
| `--theme-scrollbar-track` | `rgba(0, 0, 0, 0.2)` | — | [index.css](../web/src/index.css) |
| `--theme-overlay-shadow` | `rgba(0, 0, 0, 0.35)` | — | [MetricHistoryChart.css](../web/src/components/dashboard/MetricHistoryChart.css) |
| `--theme-overlay-scrim` | `rgb(0 0 0 / 0.6)` | `rgb(0 0 0 / 0.8)` | [AdminMobileMenu.tsx](../web/src/components/admin/AdminMobileMenu.tsx) |
| `--theme-overlay-scrim-muted` | `rgb(0 0 0 / 0.2)` | — | [MultiSelectFilter.tsx](../web/src/components/ui/MultiSelectFilter.tsx) |
| `--theme-shadow-soft` | `0 20px 25px -5px rgb(226 232 240 / 0.6), 0 8px 10px -6px rgb(226 232 240 / 0.6)` | `0 20px 25px -5px rgb(0 0 0 / 0.4), 0 8px 10px -6px rgb(0 0 0 / 0.4)` | [primitives.css](../web/src/styles/primitives.css) |
| `--theme-shadow-float` | `0 25px 50px -12px rgb(226 232 240 / 0.6)` | `0 25px 50px -12px rgb(0 0 0 / 0.4)` | [primitives.css](../web/src/styles/primitives.css) |
| `--theme-tooltip-bg` | `#111827` | `#374151` | [Tooltip.tsx](../web/src/components/ui/Tooltip.tsx) |
| `--theme-tooltip-border` | `rgb(55 65 81 / 0.5)` | — | [Tooltip.tsx](../web/src/components/ui/Tooltip.tsx) |
| `--theme-tooltip-fg` | `#ffffff` | — | [Tooltip.tsx](../web/src/components/ui/Tooltip.tsx) |
| `--theme-control-border` | `rgba(27, 31, 36, 0.15)` | — | [recipes.css](../web/src/theme/recipes.css) |
| `--theme-control-shadow` | `rgba(27, 31, 36, 0.1)` | — | [recipes.css](../web/src/theme/recipes.css) |
| `--theme-control-shadow-subtle` | `rgba(27, 31, 36, 0.04)` | — | [recipes.css](../web/src/theme/recipes.css) |
| `--theme-control-inset` | `rgba(255, 255, 255, 0.03)` | — | [recipes.css](../web/src/theme/recipes.css) |
| `--theme-control-inset-strong` | `rgba(255, 255, 255, 0.25)` | — | [Checkbox.tsx](../web/src/components/ui/Checkbox.tsx) |
| `--theme-chart-fill` | `rgba(9, 105, 218, 0.12)` | `rgba(56, 139, 253, 0.15)` | [ThemeCanvas.tsx](../web/src/components/ThemeCanvas.tsx) |
| `--theme-chart-cursor` | `rgba(27, 31, 36, 0.25)` | `rgba(139, 148, 158, 0.25)` | [MetricHistoryChart.css](../web/src/components/dashboard/MetricHistoryChart.css) |
| `--theme-chart-grid` | `rgba(208, 215, 222, 0.9)` | `rgba(48, 54, 61, 0.8)` | [ThemeCanvas.tsx](../web/src/components/ThemeCanvas.tsx) |
| `--theme-chart-selection-bg` | `rgba(9, 105, 218, 0.22)` | `rgba(56, 139, 253, 0.28)` | [MetricHistoryChart.css](../web/src/components/dashboard/MetricHistoryChart.css) |
| `--theme-chart-selection-border` | `rgba(9, 105, 218, 0.85)` | `rgba(56, 139, 253, 0.78)` | [MetricHistoryChart.css](../web/src/components/dashboard/MetricHistoryChart.css) |
| `--theme-selection-bg-default` | `rgba(9, 105, 218, 0.2)` | `rgba(31, 111, 235, 0.7)` | [MetricHistoryChart.css](../web/src/components/dashboard/MetricHistoryChart.css) |
| `--theme-chart-tooltip-shadow` | `rgba(31, 35, 40, 0.12)` | — | [MetricHistoryChart.css](../web/src/components/dashboard/MetricHistoryChart.css) |
| `--theme-ring-muted` | `rgba(140, 149, 159, 0.3)` | `rgba(139, 148, 158, 0.3)` | [pages.css](../web/src/theme/pages.css) |
| `--theme-focus-ring` | `#0969da` | `#1f6feb` | [AdminSidebar.tsx](../web/src/components/admin/AdminSidebar.tsx) |
| `--theme-focus-ring-offset` | `#ffffff` | `#0a0a0a` | [controls.css](../web/src/theme/components/controls.css) |
| `--theme-login-submit-gradient` | `linear-gradient(to right, #0969da, #1f6feb)` | — | [primitives.css](../web/src/styles/primitives.css) |
| `--theme-login-submit-gradient-hover` | `linear-gradient(to right, #0550ae, #0969da)` | — | [primitives.css](../web/src/styles/primitives.css) |
| `--theme-login-submit-shine-gradient` | `linear-gradient( to right, transparent, rgb(255 255 255 / 0.15), transparent )` | — | [primitives.css](../web/src/styles/primitives.css) |
| `--theme-login-card-edge-gradient` | `linear-gradient( to right, transparent, rgb(9 105 218 / 0.45), transparent )` | — | [primitives.css](../web/src/styles/primitives.css) |
| `--theme-login-card-edge-gradient-hover` | `linear-gradient( to right, transparent, rgb(56 139 253 / 0.72), transparent )` | — | [primitives.css](../web/src/styles/primitives.css) |
| `--theme-login-page-gradient-light` | `radial-gradient( circle at 50% 0%, var(--theme-page-gradient-light-start) 0%, var(--theme-bg-muted) 45%, var(--theme-bg-muted) 100% )` | — | [primitives.css](../web/src/styles/primitives.css) |
| `--theme-login-page-gradient-dark` | `radial-gradient( circle at 50% 0%, var(--theme-canvas-subtle) 0%, var(--theme-bg-default) 50%, var(--theme-bg-default) 100% )` | — | [primitives.css](../web/src/styles/primitives.css) |
| `--theme-login-page-grid` | `linear-gradient(var(--theme-page-grid) 1px, transparent 1px), linear-gradient(90deg, var(--theme-page-grid) 1px, transparent 1px)` | — | [primitives.css](../web/src/styles/primitives.css) |
| `--theme-admin-page-gradient-light` | `radial-gradient( circle at 50% 0%, var(--theme-page-gradient-light-start) 0%, var(--theme-bg-muted) 45%, var(--theme-bg-muted) 100% )` | — | [primitives.css](../web/src/styles/primitives.css) |
| `--theme-admin-page-gradient-dark` | `radial-gradient( circle at 50% 0%, var(--theme-canvas-subtle) 0%, var(--theme-bg-default) 50%, var(--theme-bg-default) 100% )` | — | [primitives.css](../web/src/styles/primitives.css) |
| `--theme-admin-page-grid` | `linear-gradient(var(--theme-page-grid) 1px, transparent 1px), linear-gradient(90deg, var(--theme-page-grid) 1px, transparent 1px)` | — | [primitives.css](../web/src/styles/primitives.css) |
| `--theme-canvas-subtle` | — | `#161b22` | [GroupManager.tsx](../web/src/components/admin/GroupManager.tsx) |
| `--theme-canvas-muted` | — | `#21262d` | [AlertChannelsPanel.tsx](../web/src/components/admin/alertManager/AlertChannelsPanel.tsx) |
| `--theme-canvas-selected` | — | `#1f242c` | [MultiSelectFilter.tsx](../web/src/components/ui/MultiSelectFilter.tsx) |
| `--theme-border-translucent` | — | `rgba(255, 255, 255, 0.15)` | [recipes.css](../web/src/theme/recipes.css) |

## recipes.css

| Property · 属性 | Base · 基础 | Dark · 深色 | Used by · 使用位置 |
| --- | --- | --- | --- |
| `--card-bg` | `initial` | — | [surfaces.css](../web/src/theme/components/surfaces.css) |
| `--card-radius` | `initial` | — | [surfaces.css](../web/src/theme/components/surfaces.css) |
| `--card-border` | `initial` | — | [surfaces.css](../web/src/theme/components/surfaces.css) |
| `--card-shadow` | `var(--shadow-panel)` | — | [surfaces.css](../web/src/theme/components/surfaces.css) |
| `--card-backdrop` | `initial` | — | [surfaces.css](../web/src/theme/components/surfaces.css) |
| `--button-radius` | `var(--radius-control)` | — | [controls.css](../web/src/theme/components/controls.css) |
| `--button-primary-bg` | `var(--theme-bg-success-emphasis)` | — | [controls.css](../web/src/theme/components/controls.css) |
| `--button-primary-fg` | `var(--theme-fg-on-emphasis)` | — | [controls.css](../web/src/theme/components/controls.css) |
| `--button-primary-hover` | `var(--theme-fg-success)` | — | [controls.css](../web/src/theme/components/controls.css) |
| `--button-primary-active` | `var(--theme-fg-success)` | `var(--button-primary-bg)` | [controls.css](../web/src/theme/components/controls.css) |
| `--button-secondary-bg` | `var(--theme-bg-muted)` | `var(--theme-canvas-muted)` | [controls.css](../web/src/theme/components/controls.css) |
| `--button-secondary-hover` | `var(--theme-bg-muted)` | `var(--theme-border-default)` | [controls.css](../web/src/theme/components/controls.css) |
| `--button-secondary-active` | `var(--theme-bg-button-secondary-active)` | — | [controls.css](../web/src/theme/components/controls.css) |
| `--button-shadow` | `0 1px 0 var(--theme-control-shadow), inset 0 1px 0 var(--theme-control-inset)` | `0 0 0 1px var(--theme-border-translucent)` | [controls.css](../web/src/theme/components/controls.css) |
| `--button-secondary-shadow` | `0 1px 0 var(--theme-control-shadow-subtle), inset 0 1px 0 var(--theme-control-inset-strong)` | `var(--button-shadow)` | [controls.css](../web/src/theme/components/controls.css) |
| `--button-danger-shadow` | `var(--button-shadow)` | `0 1px 0 var(--theme-border-translucent), inset 0 1px 0 var(--theme-control-inset)` | [controls.css](../web/src/theme/components/controls.css) |
| `--button-danger-hover` | `var(--theme-bg-button-danger-hover)` | — | [controls.css](../web/src/theme/components/controls.css) |
| `--button-danger-active` | `var(--theme-bg-button-danger-active)` | — | [controls.css](../web/src/theme/components/controls.css) |
| `--button-danger-bg` | `var(--theme-bg-danger-emphasis)` | — | [controls.css](../web/src/theme/components/controls.css) |
| `--button-border` | `var(--theme-control-border)` | `var(--theme-border-translucent)` | [controls.css](../web/src/theme/components/controls.css) |
| `--input-bg` | `color-mix(in oklab, var(--theme-surface-info) 70%, transparent)` | `var(--theme-bg-default)` | [controls.css](../web/src/theme/components/controls.css) |
| `--input-border` | `var(--theme-border-subtle)` | `var(--theme-border-default)` | [controls.css](../web/src/theme/components/controls.css) |
| `--input-radius` | `0.375rem` | — | [controls.css](../web/src/theme/components/controls.css) |
| `--input-focus` | `var(--theme-bg-accent-emphasis)` | — | [controls.css](../web/src/theme/components/controls.css) |
| `--modal-bg` | `var(--theme-bg-default)` | `var(--theme-bg-inset)` | [surfaces.css](../web/src/theme/components/surfaces.css) |
| `--modal-radius` | `var(--radius-panel)` | — | [surfaces.css](../web/src/theme/components/surfaces.css) |
| `--modal-shadow` | `0 25px 50px -12px rgb(0 0 0 / 0.25)` | — | [surfaces.css](../web/src/theme/components/surfaces.css) |
| `--table-bg` | `var(--theme-bg-default)` | — | [surfaces.css](../web/src/theme/components/surfaces.css) |
| `--table-head-bg` | `var(--theme-bg-muted)` | `var(--theme-canvas-subtle)` | [surfaces.css](../web/src/theme/components/surfaces.css) |
| `--table-head-fg` | `var(--theme-fg-default)` | — | [surfaces.css](../web/src/theme/components/surfaces.css) |
| `--table-border` | `var(--theme-border-subtle)` | `var(--theme-border-default)` | [surfaces.css](../web/src/theme/components/surfaces.css) |
| `--dashboard-max-width` | `102.5rem` | — | [pages.css](../web/src/theme/pages.css) |
| `--dashboard-bg` | `var(--theme-bg-muted)` | `var(--theme-bg-default)` | [pages.css](../web/src/theme/pages.css) |
| `--dashboard-image` | `var(--theme-page-image)` | — | [pages.css](../web/src/theme/pages.css) |
| `--dashboard-summary-bg` | `var(--theme-bg-default)` | — | [DashboardLayout.tsx](../web/src/pages/dashboard/DashboardLayout.tsx) |
| `--dashboard-throughput-column` | `auto` | — | [DashboardLayout.tsx](../web/src/pages/dashboard/DashboardLayout.tsx) |
| `--dashboard-server-bg` | `var(--theme-bg-default)` | — | [pages.css](../web/src/theme/pages.css) |
| `--dashboard-server-radius` | `var(--radius-panel)` | — | [pages.css](../web/src/theme/pages.css) |
| `--login-card-bg` | `var(--theme-surface-overlay)` | — | [pages.css](../web/src/theme/pages.css) |
| `--login-card-radius` | `1rem` | — | [pages.css](../web/src/theme/pages.css) |
| `--admin-image` | `var(--theme-page-image)` | — | [primitives.css](../web/src/styles/primitives.css) |
| `--primitive-btn-ring-offset` | `var(--theme-bg-default)` | — | [primitives.css](../web/src/styles/primitives.css) |
| `--primitive-btn-focus-ring` | `#0969da` | `var(--theme-fg-accent)` | [primitives.css](../web/src/styles/primitives.css) |
| `--primitive-btn-icon-size` | `2.25rem` | — | [primitives.css](../web/src/styles/primitives.css) |
| `--primitive-btn-icon-radius` | `9999px` | — | [primitives.css](../web/src/styles/primitives.css) |
| `--primitive-btn-icon-border` | `var(--theme-border-default)` | — | [primitives.css](../web/src/styles/primitives.css) |
| `--primitive-btn-icon-bg` | `rgb(255 255 255 / 0.8)` | `rgb(1 4 9 / 0.82)` | [primitives.css](../web/src/styles/primitives.css) |
| `--primitive-btn-icon-shadow` | `0 1px 2px rgb(15 23 42 / 0.08)` | `0 1px 2px rgb(0 0 0 / 0.28)` | [primitives.css](../web/src/styles/primitives.css) |
| `--primitive-btn-icon-fg` | `var(--theme-fg-default)` | — | [primitives.css](../web/src/styles/primitives.css) |
| `--primitive-btn-icon-hover-border` | `rgb(9 105 218 / 0.4)` | `rgb(68 147 248 / 0.42)` | [primitives.css](../web/src/styles/primitives.css) |
| `--primitive-btn-icon-hover-bg` | `rgb(255 255 255 / 0.92)` | `rgb(13 17 23 / 0.95)` | [primitives.css](../web/src/styles/primitives.css) |
| `--primitive-btn-icon-hover-fg` | `#0969da` | `var(--theme-fg-accent)` | [primitives.css](../web/src/styles/primitives.css) |
| `--primitive-btn-icon-danger-fg` | `var(--theme-bg-danger-emphasis)` | — | [primitives.css](../web/src/styles/primitives.css) |
| `--primitive-btn-icon-danger-hover-border` | `var(--theme-border-danger-hover)` | — | [primitives.css](../web/src/styles/primitives.css) |
| `--primitive-btn-icon-danger-hover-bg` | `var(--theme-bg-danger-muted)` | — | [primitives.css](../web/src/styles/primitives.css) |
| `--primitive-icon-ghost-size` | `2rem` | — | [primitives.css](../web/src/styles/primitives.css) |
| `--primitive-icon-ghost-radius` | `0.375rem` | — | [primitives.css](../web/src/styles/primitives.css) |
| `--primitive-icon-ghost-border` | `transparent` | — | [primitives.css](../web/src/styles/primitives.css) |
| `--primitive-icon-ghost-bg` | `transparent` | — | [primitives.css](../web/src/styles/primitives.css) |
| `--primitive-icon-ghost-fg` | `var(--theme-fg-muted)` | — | [primitives.css](../web/src/styles/primitives.css) |
| `--primitive-icon-ghost-hover-border` | `var(--theme-border-default)` | — | [primitives.css](../web/src/styles/primitives.css) |
| `--primitive-icon-ghost-hover-bg` | `var(--theme-bg-muted)` | `var(--theme-canvas-subtle)` | [primitives.css](../web/src/styles/primitives.css) |
| `--primitive-icon-ghost-hover-fg` | `var(--theme-fg-default)` | — | [primitives.css](../web/src/styles/primitives.css) |
| `--primitive-menu-pop-width` | `20rem` | — | [primitives.css](../web/src/styles/primitives.css) |
| `--primitive-menu-pop-radius` | `0.75rem` | — | [primitives.css](../web/src/styles/primitives.css) |
| `--primitive-menu-pop-border` | `var(--theme-border-default)` | — | [primitives.css](../web/src/styles/primitives.css) |
| `--primitive-menu-pop-bg` | `var(--theme-bg-default)` | — | [primitives.css](../web/src/styles/primitives.css) |
| `--primitive-menu-pop-shadow` | `0 20px 25px -5px rgb(226 232 240 / 0.5), 0 8px 10px -6px rgb(226 232 240 / 0.5)` | `0 20px 25px -5px rgb(0 0 0 / 0.45), 0 8px 10px -6px rgb(0 0 0 / 0.35)` | [primitives.css](../web/src/styles/primitives.css) |
| `--primitive-menu-head-min-height` | `3rem` | — | [primitives.css](../web/src/styles/primitives.css) |
| `--primitive-menu-head-padding-y` | `0.5rem` | — | [primitives.css](../web/src/styles/primitives.css) |
| `--primitive-menu-head-padding-x` | `1rem` | — | [primitives.css](../web/src/styles/primitives.css) |
| `--primitive-menu-item-min-height` | `2rem` | — | [primitives.css](../web/src/styles/primitives.css) |
| `--primitive-menu-item-radius` | `0.375rem` | — | [primitives.css](../web/src/styles/primitives.css) |
| `--primitive-menu-item-padding-y` | `0.375rem` | — | [primitives.css](../web/src/styles/primitives.css) |
| `--primitive-menu-item-padding-x` | `0.5rem` | — | [primitives.css](../web/src/styles/primitives.css) |
| `--primitive-menu-item-fg` | `var(--theme-fg-default)` | — | [primitives.css](../web/src/styles/primitives.css) |
| `--primitive-menu-item-hover-bg` | `var(--theme-bg-muted)` | `var(--theme-canvas-subtle)` | [primitives.css](../web/src/styles/primitives.css) |
