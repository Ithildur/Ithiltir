import { readFileSync, readdirSync, writeFileSync } from "node:fs";
import { fileURLToPath } from "node:url";

process.chdir(fileURLToPath(new URL("../", import.meta.url)));
const read = (path) => readFileSync(path, "utf8");
const output = (path, content) => {
  if (!process.argv.includes("--check")) return writeFileSync(path, content);
  if (read(path) !== content)
    throw new Error(`Run node scripts/theme-reference.mjs to update ${path}`);
};

// Both source files contain only root declarations in the base and dark modes.
function variables(file) {
  const entries = new Map();
  const css = read("web/src/" + file).replace(/\/\*[^]*?\*\//g, "");
  for (const [, dark, block] of css.matchAll(/:root(\.dark)?\s*\{([^}]+)\}/g)) {
    for (const [, name, raw] of block.matchAll(/(--[a-z0-9-]+):([^;]+);/g)) {
      const values = entries.get(name) ?? {};
      values[dark ? "dark" : "base"] = raw.trim().replace(/\s+/g, " ");
      entries.set(name, values);
    }
  }
  return entries;
}

const tokenFile = "theme/themes/default.css";
const recipeFile = "theme/recipes.css";
const tokens = variables(tokenFile);
const recipes = variables(recipeFile);
const all = new Map([...tokens, ...recipes]);
const consumers = new Map();
function record(source, file) {
  for (const [name] of source.matchAll(/--[a-z0-9-]+/g)) {
    if (!all.has(name)) continue;
    const files = consumers.get(name) ?? new Set();
    files.add(file);
    consumers.set(name, files);
  }
}
for (const path of readdirSync("web/src", { recursive: true }).sort()) {
  const file = path.replaceAll("\\", "/");
  if (
    ![tokenFile, recipeFile].includes(file) &&
    !file.startsWith("theme/starter/") &&
    /\.(tsx?|css)$/.test(file)
  ) {
    record(read("web/src/" + file), file);
  }
}
// Include dependencies reached through another consumed property's default.
for (const name of consumers.keys()) {
  const { base, dark } = all.get(name);
  record([base, dark].join(" "), recipes.has(name) ? recipeFile : tokenFile);
}

const lines = [
  "# Theme variables · 主题变量",
  "",
  "[Author guide](themes.md) · [制作指南](themes_CN.md)",
  "",
  "The dark column lists overrides only. `initial` keeps the component-specific fallback. Each row links to one consumer.",
  "",
  "深色列仅列出差异。默认值 `initial` 让各组件保留自己的回退值。每行链接到一个使用位置。",
  "",
];
const code = (value) => (value ? "`" + value + "`" : "—");
for (const [section, entries] of [
  ["tokens.css", tokens],
  ["recipes.css", recipes],
]) {
  lines.push(
    "## " + section,
    "",
    "| Property · 属性 | Base · 基础 | Dark · 深色 | Used by · 使用位置 |",
    "| --- | --- | --- | --- |",
  );
  for (const [name, values] of entries) {
    const files = consumers.get(name);
    if (!files) {
      if (entries === recipes) throw new Error("No consumer for " + name);
      continue;
    }
    const [file] = files;
    const link = "[" + file.split("/").at(-1) + "](../web/src/" + file + ")";
    lines.push(
      "| " +
        [
          code(name),
          code(values.base),
          code(values.dark === values.base ? undefined : values.dark),
          link,
        ].join(" | ") +
        " |",
    );
  }
  lines.push("");
}
output("docs/theme-variables.md", lines.join("\n"));
output(
  "internal/theme/recipes.txt",
  [...recipes.keys()].sort().join("\n") + "\n",
);
