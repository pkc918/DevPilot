package main

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"path"
	"strconv"
	"strings"
	"time"
)

type UpdateStatus struct {
	CurrentVersion string `json:"currentVersion"`
	LatestVersion  string `json:"latestVersion"`
	HasUpdate      bool   `json:"hasUpdate"`
	ReleaseURL     string `json:"releaseUrl"`
}

type UpdateChecker interface {
	Check(ctx context.Context, currentVersion string) (UpdateStatus, error)
}

type HTTPUpdateChecker struct {
	Client   *http.Client
	Endpoint string
}

func NewGitHubUpdateChecker() *HTTPUpdateChecker {
	return &HTTPUpdateChecker{
		Client:   &http.Client{Timeout: 10 * time.Second},
		Endpoint: ReleaseAPIURL,
	}
}

func (c *HTTPUpdateChecker) Check(ctx context.Context, currentVersion string) (UpdateStatus, error) {
	endpoint := c.Endpoint
	if endpoint == "" {
		endpoint = ReleaseAPIURL
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return UpdateStatus{}, err
	}
	req.Header.Set("User-Agent", "DevPilot-"+currentGOOS())
	req.Header.Set("Accept", "application/vnd.github+json")
	client := c.Client
	if client == nil {
		client = &http.Client{Timeout: 10 * time.Second}
	}
	resp, err := client.Do(req)
	if err != nil {
		return UpdateStatus{}, fmt.Errorf("无法连接 GitHub 检查更新：%w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return UpdateStatus{}, fmt.Errorf("检查更新失败：GitHub 返回 HTTP %d", resp.StatusCode)
	}
	body, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if err != nil {
		return UpdateStatus{}, fmt.Errorf("读取更新信息失败：%w", err)
	}
	var release struct {
		TagName string `json:"tag_name"`
		HTMLURL string `json:"html_url"`
	}
	if err := json.Unmarshal(body, &release); err != nil {
		return UpdateStatus{}, fmt.Errorf("无法解析更新信息：%w", err)
	}
	if strings.TrimSpace(release.TagName) == "" {
		return UpdateStatus{}, fmt.Errorf("更新信息缺少版本号")
	}
	latest := strings.TrimLeft(strings.TrimSpace(release.TagName), "vV")
	releaseURL := strings.TrimSpace(release.HTMLURL)
	if releaseURL == "" {
		releaseURL = ReleasePageURL
	}
	return UpdateStatus{
		CurrentVersion: strings.TrimLeft(currentVersion, "vV"),
		LatestVersion:  latest,
		HasUpdate:      CompareVersions(latest, currentVersion) > 0,
		ReleaseURL:     releaseURL,
	}, nil
}

func CompareVersions(left, right string) int {
	a := parseVersionParts(left)
	b := parseVersionParts(right)
	length := max(len(a), len(b))
	for i := 0; i < length; i++ {
		var av, bv int
		if i < len(a) {
			av = a[i]
		}
		if i < len(b) {
			bv = b[i]
		}
		if av > bv {
			return 1
		}
		if av < bv {
			return -1
		}
	}
	return 0
}

func parseVersionParts(version string) []int {
	version = strings.TrimSpace(version)
	version = strings.TrimLeft(version, "vV")
	rawParts := strings.Split(version, ".")
	parts := make([]int, 0, len(rawParts))
	for _, raw := range rawParts {
		digits := ""
		for _, r := range raw {
			if r < '0' || r > '9' {
				break
			}
			digits += string(r)
		}
		value, _ := strconv.Atoi(digits)
		parts = append(parts, value)
	}
	return parts
}

func IsDevPilotReleaseURL(raw string) bool {
	parsed, err := url.Parse(strings.TrimSpace(raw))
	if err != nil || !strings.EqualFold(parsed.Scheme, "https") ||
		parsed.User != nil || parsed.Port() != "" ||
		!strings.EqualFold(parsed.Hostname(), "github.com") {
		return false
	}
	base := "/" + ReleaseRepo + "/releases"
	cleaned := path.Clean(parsed.Path)
	return cleaned == base || strings.HasPrefix(cleaned, base+"/")
}
