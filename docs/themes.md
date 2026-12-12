# Creating Ithiltir themes

[简体中文](themes_CN.md) · [Variable reference](theme-variables.md) · [Frost starter](../web/src/theme/starter) · [Operator source](../internal/theme/builtin/operator)

## Start from an example

1. Open `/theme-studio` on a Dash site. No login is required. Choose the translucent cards in [Frost](../web/src/theme/starter/preview.png) or the compact status strip in [Operator](../internal/theme/builtin/operator/preview.png). Each example keeps its own draft as you switch. The studio uses `operator-custom` for the editable copy because `operator` is reserved. Switch between light and dark previews and try the chart's loading, empty and offline states.
2. Set your own `id`, `name` and `version` in `theme.json`. Edit the two CSS files and download each file into one directory. You can also copy the starter directory directly. Download your changes before reloading or closing the tab.
3. Put local images in `assets/`. Use **Open files** to preview source files and images. Drafts stay in your browser. The isolated preview shows component styles, with scripts disabled. Select **Dashboard** to try the layout, filters and details with sample data. The packer performs final validation.
4. Run the command below with the same Dash version as your site. Upload the resulting archive under **System Settings → Skins** and apply it. No frontend build is needed.

```sh
dash pack-theme -src ./frost -out ./frost.zip
```

An upload with the same ID replaces that package and refreshes it if active. Check mobile layout, keyboard focus, charts and alert states on a test instance before distributing a skin. Installed images are public.

## Build a list theme with two files

Create a directory named `tide/`. Save these blocks as `theme.json` and `tokens.css` respectively. Tide shows a summary strip and a node list with details in a drawer. It keeps the default admin layout.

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

Run the packer from the parent of `tide/`.

```sh
dash pack-theme -src ./tide -out ./tide.zip
```

Open both source files together in the studio. Select **Dashboard** and open a node's details to check the drawer. Change `drawer` to `expand` for inline details. If the installed theme still shows cards, check your **Node layout** preferences.

## Layout reference

Put `theme.json` and a nonempty `tokens.css` directly at the ZIP root. Optional files include `recipes.css`, `preview.png`, a UTF-8 `README.md` and images under `assets/`.

Admins can click the thumbnail to enlarge it. If you copy an example directory, replace `preview.png` with a screenshot of your theme using sample data or remove the file.

`name`, `version`, `author` and `description` allow up to 128, 64, 128 and 2000 Unicode characters respectively. Unknown fields and control characters in text are rejected. `format_version` selects the package format. Authors set the release string in `version`. IDs match `[a-z0-9][a-z0-9_-]{0,63}`. The ID `default` and built-in IDs are reserved. Author and description are optional.

`layout` is required. Use `"layout": {}` to keep the default layout while changing styles. To replace flipping with inline details, set `"layout": {"dashboard": {"nodes": {"details": "expand"}}}`. The table omits the `layout.` prefix. Omitted fields use their defaults.

| Field | Options | Default |
| --- | --- | --- |
| `admin.navigation` | `sidebar`, `topbar` | `sidebar` |
| `admin.frame` | `layered`, `flat` | `layered` |
| `dashboard.navigation` | `topbar`, `floating`, `sidebar` | `topbar` |
| `dashboard.width` | `contained`, `fluid` | `contained` |
| `dashboard.summary` | `cards`, `strip`, `hidden` | `cards` |
| `dashboard.density` | `comfortable`, `compact` | `comfortable` |
| `dashboard.nodes.view` | `grid`, `list`, `table` | `grid` |
| `dashboard.nodes.details` | `flip`, `expand`, `drawer`, `modal`, `page` | Grid `flip`, otherwise `expand` |
| `dashboard.nodes.metrics` | `ring`, `bar`, `number`, `trend` | Grid `ring`, otherwise `bar` |

- `dashboard.regions` orders the page. Keep `nodes`. Omit `summary` to hide it. Add `group-filter` to place the filter separately. Otherwise it stays with the summary or above the nodes when the summary is hidden.
- `dashboard.nodes.regions` orders card sections, list fields and table columns. Keep `identity`. Other regions can be omitted. Default page order is `summary`, `nodes`. Default node order is `identity`, `metrics`, `network`, `load`, `uptime`, `actions`. Unknown or duplicate regions and `flip` outside a grid fail package validation.
- `page` opens a visible node at `/?node=<id>`. The `trend` chart retains the last 24 distinct sample times while mounted. It resets on remount or reload.
- Set `--dashboard-max-width` in `recipes.css` to customize the contained width. On narrow screens a sidebar becomes a top bar and table fields stack per node.
- Visitors can override the view and details independently in **Node layout** on desktop or **Settings** on mobile. Choose **Default** to reset either choice. Studio previews ignore personal preferences.

## Styles and images

Both files accept custom properties under `:root` for both modes and `:root.dark` for dark overrides. Omitted properties keep their application defaults.

Use `tokens.css` for colors, font stacks, radii, shadows, blur and backgrounds. Use `--local-*` for private variables. This example references `assets/sky.webp`.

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

Use `recipes.css` for the [listed component properties](theme-variables.md#recipescss) covering controls, cards, dialogs, tables, menus and pages. Values follow the corresponding CSS property's syntax.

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

- Supported functions include `var()`, colors, gradients, math and filters. See [allowedFunction](../internal/theme/css.go) for the complete list. Ordinary declarations, arbitrary selectors, `@import`, `!important`, `url()`, remote resources and scripts are unsupported.
- Images must be PNG, JPEG or WebP. Names match `[a-z0-9][a-z0-9_-]{0,95}\.(png|jpg|jpeg|webp)`. Each image is limited to 5 MiB and 4096 pixels on either axis. No nested directories, symlinks or duplicate names. The separate PNG preview has the same dimension limit.
- The ZIP allows 32 entries, 20 MiB compressed, 50 MiB extracted and 20 MiB per file. The manifest is limited to 64 KiB and README to 256 KiB. Each CSS file is limited to 1 MiB and 1024 declarations. Property names allow 128 bytes and values allow 4096 Unicode characters.

## Migration and recovery

Only v2 is supported. In older manifests, rename `skin` to `layout` and `admin.shell` to `admin.navigation` inside it. For v1 packages, also set `"format_version": 2`, remove `[data-theme=…]` from selectors and move component properties to `recipes.css`. Repack and upload with the original ID. An unmigrated active package is marked broken and falls back to the default. Dash leaves old files on disk.

Administrators can save and enable **Custom CSS** under **System Settings → Skins**. These rules persist across package changes. Useful hooks include `.ui-card`, `.ui-button-primary`, `.ui-input`, `.ui-modal`, `.ui-table`, `[data-page="dashboard"]`, `[data-slot="summary"]` and `[data-slot="server-grid"]`. DOM nesting and Tailwind classes can change between releases.

**Enable only trusted CSS.** Enabled rules are public. They can request external images or hide login and admin controls. Open `/admin?tab=system&system_tab=themes&safe-theme=1` directly to bypass both stylesheets. Disable the override or select another package, save and exit recovery mode.

After changing default styles or component properties, maintainers run `node scripts/theme-reference.mjs` at the repository root to update the reference and server recipe list. Pass `--check` to check for drift.
