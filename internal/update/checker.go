// Package update 实现版本更新检查与版本号比较。
package update

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/sshgo/sshgo-desktop/internal/version"
)

type response struct {
	Version string `json:"Version"`
	Notes   string `json:"notes"`
}

// Check 请求更新接口并比较版本，网络或解析错误直接返回。
func Check() (string, string, error) {
	return CheckFromURL(version.UpdateCheckURL)
}

// CheckFromURL 使用指定地址执行更新检查（便于测试）。
func CheckFromURL(url string) (string, string, error) {
	client := &http.Client{Timeout: 5 * time.Second}
	req, err := http.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return "", "", err
	}
	req.Header.Set("User-Agent", version.UserAgent())

	resp, err := client.Do(req)
	if err != nil {
		return "", "", err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return "", "", fmt.Errorf("更新接口返回状态码 %d", resp.StatusCode)
	}
	body, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if err != nil {
		return "", "", err
	}
	var payload response
	if err := json.Unmarshal(body, &payload); err != nil {
		return "", "", err
	}
	return strings.TrimSpace(payload.Version), payload.Notes, nil
}

// HasUpdate 判断远端版本与当前版本是否不一致（版本号对不上即需要更新）。
func HasUpdate(remote string) bool {
	return strings.TrimSpace(remote) != "" && strings.TrimSpace(remote) != version.Version
}

// IsNewer 判断 remote 版本是否高于 local，按“年.月.日”逐段数值比较。
func IsNewer(remote, local string) bool {
	return compare(remote, local) > 0
}

func compare(a, b string) int {
	aParts := strings.Split(strings.TrimSpace(a), ".")
	bParts := strings.Split(strings.TrimSpace(b), ".")
	maxLen := len(aParts)
	if len(bParts) > maxLen {
		maxLen = len(bParts)
	}
	for i := 0; i < maxLen; i++ {
		var av, bv int
		if i < len(aParts) {
			av, _ = strconv.Atoi(strings.TrimSpace(aParts[i]))
		}
		if i < len(bParts) {
			bv, _ = strconv.Atoi(strings.TrimSpace(bParts[i]))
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
