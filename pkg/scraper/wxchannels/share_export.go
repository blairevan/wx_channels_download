package wxchannels

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

const share_feed_info_api = "https://channels.weixin.qq.com/finder-preview/api/feed/get_feed_info"

var share_export_http_client = &http.Client{Timeout: 10 * time.Second}

// resolve_share_export_id maps an SPH short link to its export id through the
// public preview API, so the injected page only has to resolve an eid. The
// page-side resolution uses a relative request that can hang inside LiteApp.
func resolve_share_export_id(raw_url string) (string, error) {
	parts, err := ParseSphShareURL(raw_url)
	if err != nil {
		return "", err
	}
	payload, err := json.Marshal(map[string]any{
		"baseReq":  map[string]string{"generalToken": ""},
		"shortUri": parts.ID,
	})
	if err != nil {
		return "", err
	}
	req, err := http.NewRequest(http.MethodPost, share_feed_info_api, strings.NewReader(string(payload)))
	if err != nil {
		return "", err
	}
	req.Header.Set("Accept", "application/json, text/plain, */*")
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Origin", "https://channels.weixin.qq.com")
	req.Header.Set("Referer", "https://channels.weixin.qq.com/finder-preview/pages/sph?id="+url.QueryEscape(parts.ID))
	req.Header.Set("User-Agent", "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/148.0.0.0 Safari/537.36")

	resp, err := share_export_http_client.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", err
	}
	var result struct {
		ErrCode int    `json:"errCode"`
		ErrMsg  string `json:"errMsg"`
		Data    struct {
			SceneInfo struct {
				DynamicExportId string `json:"dynamicExportId"`
			} `json:"sceneInfo"`
		} `json:"data"`
	}
	if err := json.Unmarshal(body, &result); err != nil {
		return "", fmt.Errorf("parse share feed info: %w", err)
	}
	if result.ErrCode != 0 {
		return "", fmt.Errorf("share feed info error %d: %s", result.ErrCode, result.ErrMsg)
	}
	export_id := strings.TrimSpace(result.Data.SceneInfo.DynamicExportId)
	if export_id == "" {
		return "", errors.New("share feed info missing dynamicExportId")
	}
	return export_id, nil
}
