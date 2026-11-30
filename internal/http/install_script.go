package httpserver

import (
	"embed"
	"fmt"
	"path"
	"strings"

	"dash/internal/config"
)

const (
	downloadSchemeToken = "__DOWNLOAD_SCHEME__"
	downloadHostToken   = "__DOWNLOAD_HOST__"
	downloadPathToken   = "__DOWNLOAD_PATH__"
	appLanguageToken    = "__APP_LANGUAGE__"
)

//go:embed installscript/linux/install_node.sh installscript/macos/install_node.sh installscript/windows/install_node.ps1
var installScriptTemplates embed.FS

//go:embed installscript/http_url_parts.sh
var httpURLParts string

//go:embed installscript/curl_download.sh
var curlDownload string

func renderInstallScript(cfg *config.Config, platform string) ([]byte, error) {
	if cfg == nil {
		return nil, fmt.Errorf("config is nil")
	}

	templatePath, err := installScriptTemplatePath(platform)
	if err != nil {
		return nil, err
	}

	templateBytes, err := installScriptTemplates.ReadFile(templatePath)
	if err != nil {
		return nil, fmt.Errorf("read install script template %s: %w", templatePath, err)
	}

	rendered := renderTemplate(
		string(templateBytes),
		cfg.App.PublicURLScheme,
		cfg.App.PublicURLHost,
		publicDownloadPath(cfg.App.PublicURLBasePath, platform),
		cfg.App.EffectiveLanguage(),
	)
	return []byte(rendered), nil
}

func installScriptTemplatePath(platform string) (string, error) {
	switch platform {
	case "linux":
		return "installscript/linux/install_node.sh", nil
	case "macos":
		return "installscript/macos/install_node.sh", nil
	case "windows":
		return "installscript/windows/install_node.ps1", nil
	default:
		return "", fmt.Errorf("unsupported platform %q", platform)
	}
}

func publicDownloadPath(basePath, platform string) string {
	p := strings.TrimPrefix(strings.TrimSpace(basePath), "/")
	if p == "" {
		return path.Join("/", "deploy", platform)
	}
	return path.Join("/", p, "deploy", platform)
}

func renderTemplate(tpl, scheme, host, dlPath, language string) string {
	out := strings.ReplaceAll(tpl, "# __HTTP_URL_PARTS__\n", httpURLParts)
	out = strings.ReplaceAll(out, "# __CURL_DOWNLOAD__\n", curlDownload)
	out = strings.ReplaceAll(out, downloadSchemeToken, scheme)
	out = strings.ReplaceAll(out, downloadHostToken, host)
	out = strings.ReplaceAll(out, downloadPathToken, dlPath)
	out = strings.ReplaceAll(out, appLanguageToken, language)
	return out
}
