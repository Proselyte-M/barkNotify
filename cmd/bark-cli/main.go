package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"strings"
	"time"
)

const (
	exitMissingKeys   = 1
	exitBadLevel      = 2
	exitBadVolume     = 3
	exitBadServer     = 4
	exitBadJSON       = 5
	exitHTTPFailure   = 6
	defaultTimeoutSec = 10
)

type intFlag struct {
	val int
	set bool
}

func (i *intFlag) Set(s string) error {
	var v int
	_, err := fmt.Sscanf(s, "%d", &v)
	if err != nil {
		return err
	}
	i.val = v
	i.set = true
	return nil
}
func (i *intFlag) String() string { return fmt.Sprintf("%d", i.val) }

type stringFlag struct {
	val string
	set bool
}

func (s *stringFlag) Set(v string) error { s.val = v; s.set = true; return nil }
func (s *stringFlag) String() string     { return s.val }

var allowedLevels = map[string]struct{}{
	"critical":     {},
	"active":       {},
	"timeSensitive": {},
	"passive":      {},
}

type payload map[string]interface{}

func addIfNotEmpty(p payload, key string, v interface{}) {
	switch vv := v.(type) {
	case string:
		if strings.TrimSpace(vv) != "" {
			p[key] = vv
		}
	case []string:
		if len(vv) > 0 {
			p[key] = vv
		}
	case int:
		// include only if non-zero OR explicitly required by spec
		if vv != 0 {
			p[key] = vv
		}
	case bool:
		if vv {
			p[key] = vv
		}
	default:
		if v != nil {
			p[key] = v
		}
	}
}

func parseDeviceKeys(jsonStr string) ([]string, error) {
	var arr []string
	dec := json.NewDecoder(strings.NewReader(jsonStr))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&arr); err != nil {
		return nil, err
	}
	return arr, nil
}

func validateServer(s string) bool {
	return strings.HasPrefix(s, "http://") || strings.HasPrefix(s, "https://")
}

func buildURL(base string) (string, error) {
	if !validateServer(base) {
		return "", errors.New("invalid server")
	}
	u, err := url.Parse(base)
	if err != nil {
		return "", err
	}
	u.Path = strings.TrimSuffix(u.Path, "/") + "/push"
	return u.String(), nil
}

func getTimeout() time.Duration {
	t := os.Getenv("BARK_TIMEOUT")
	if t == "" {
		return time.Duration(defaultTimeoutSec) * time.Second
	}
	sec := defaultTimeoutSec
	fmt.Sscanf(t, "%d", &sec)
	if sec <= 0 {
		sec = defaultTimeoutSec
	}
	return time.Duration(sec) * time.Second
}

func getClient() *http.Client {
	proxy := os.Getenv("BARK_PROXY")
	transport := &http.Transport{
		Proxy: http.ProxyFromEnvironment,
	}
	if proxy != "" {
		if pu, err := url.Parse(proxy); err == nil {
			transport.Proxy = http.ProxyURL(pu)
		}
	}
	return &http.Client{
		Timeout:   getTimeout(),
		Transport: transport,
	}
}

func postWithRetry(client *http.Client, endpoint string, body []byte, verbose bool) (*http.Response, []byte, error) {
	var resp *http.Response
	var err error
	backoffs := []time.Duration{500 * time.Millisecond, 1 * time.Second, 2 * time.Second}
	for attempt := 0; attempt < len(backoffs)+1; attempt++ {
		req, reqErr := http.NewRequest(http.MethodPost, endpoint, bytes.NewReader(body))
		if reqErr != nil {
			return nil, nil, reqErr
		}
		req.Header.Set("Content-Type", "application/json")
		if verbose {
			fmt.Fprintf(os.Stderr, "请求 %s\n", endpoint)
			fmt.Fprintf(os.Stderr, "请求体: %s\n", string(body))
		}
		resp, err = client.Do(req)
		if err != nil {
			if attempt < len(backoffs) {
				time.Sleep(backoffs[attempt])
				continue
			}
			return nil, nil, err
		}
		defer resp.Body.Close()
		respBody, rbErr := io.ReadAll(resp.Body)
		if rbErr != nil {
			return resp, nil, rbErr
		}
		if verbose {
			fmt.Fprintf(os.Stderr, "响应状态: %d\n", resp.StatusCode)
			fmt.Fprintf(os.Stderr, "响应体: %s\n", string(respBody))
		}
		if resp.StatusCode >= 500 && resp.StatusCode <= 599 && attempt < len(backoffs) {
			time.Sleep(backoffs[attempt])
			continue
		}
		return resp, respBody, nil
	}
	return resp, nil, err
}

func main() {
	var (
		title      stringFlag
		subtitle   stringFlag
		bodyF      stringFlag
		markdown   stringFlag
		deviceKey  stringFlag
		deviceKeys stringFlag
		level      stringFlag
		volume     = intFlag{val: 5}
		badge      intFlag
		call       intFlag
		autoCopy   intFlag
		copyF      stringFlag
		sound      stringFlag
		icon       stringFlag
		image      stringFlag
		group      stringFlag
		ciphertext stringFlag
		isArchive  intFlag
		urlF       stringFlag
		action     stringFlag
		id         stringFlag
		deleteF    intFlag
		server     stringFlag
		verbose    bool
	)

	flag.Var(&title, "title", "推送标题（必填）")
	flag.Var(&subtitle, "subtitle", "推送副标题")
	flag.Var(&bodyF, "body", "推送内容")
	flag.Var(&markdown, "markdown", "推送内容（支持基础 Markdown；若传此字段则忽略 body）")
	flag.Var(&deviceKey, "device_key", "设备 key（与 device_keys 二选一必填）")
	flag.Var(&deviceKeys, "device_keys", "批量推送的 key 数组，格式为 JSON 字符串，如 [\"k1\",\"k2\"]")
	flag.Var(&level, "level", "推送中断级别：critical / active / timeSensitive / passive")
	flag.Var(&volume, "volume", "重要警告音量，0–10，默认 5")
	flag.Var(&badge, "badge", "角标数字")
	flag.Var(&call, "call", "传 1 时铃声循环")
	flag.Var(&autoCopy, "autoCopy", "传 1 时自动复制")
	flag.Var(&copyF, "copy", "指定复制的内容")
	flag.Var(&sound, "sound", "铃声名称")
	flag.Var(&icon, "icon", "自定义图标 URL")
	flag.Var(&image, "image", "推送图片 URL")
	flag.Var(&group, "group", "消息分组")
	flag.Var(&ciphertext, "ciphertext", "加密推送密文")
	flag.Var(&isArchive, "isArchive", "传 1 保存推送，其余不保存，不传按 App 内设置")
	flag.Var(&urlF, "url", "点击跳转 URL（支持 URL Scheme 与 Universal Link）")
	flag.Var(&action, "action", "传 none 时不弹窗")
	flag.Var(&id, "id", "更新通知用的唯一字符串 ID")
	flag.Var(&deleteF, "delete", "传 1 时删除通知，需同时传 --id")
	flag.Var(&server, "server", "Bark 服务器地址（必填，示例： http://123/）")
	flag.BoolVar(&verbose, "verbose", false, "打印完整请求与响应详情")

	flag.Parse()

	if !title.set {
		// Bark允许无title，但规格此处写明必填
		fmt.Fprintln(os.Stderr, "缺少必填参数: title")
		os.Exit(exitMissingKeys)
	}

	var keys []string
	if deviceKey.set && strings.TrimSpace(deviceKey.val) != "" {
		keys = []string{deviceKey.val}
	}
	if deviceKeys.set {
		if strings.TrimSpace(deviceKeys.val) == "" {
			// empty string provided -> treat as missing
		} else {
			arr, err := parseDeviceKeys(deviceKeys.val)
			if err != nil {
				fmt.Fprintln(os.Stderr, err.Error())
				os.Exit(exitBadJSON)
			}
			keys = append(keys, arr...)
		}
	}
	if len(keys) == 0 {
		fmt.Fprintln(os.Stderr, "缺少 device_key 或 device_keys")
		os.Exit(exitMissingKeys)
	}
	if level.set {
		if _, ok := allowedLevels[level.val]; !ok {
			fmt.Fprintln(os.Stderr, "非法 level 值")
			os.Exit(exitBadLevel)
		}
	}
	if volume.val < 0 || volume.val > 10 {
		fmt.Fprintln(os.Stderr, "非法 volume 范围（0–10）")
		os.Exit(exitBadVolume)
	}
	if !server.set || !validateServer(server.val) {
		fmt.Fprintln(os.Stderr, "非法 server，必须以 http:// 或 https:// 开头")
		os.Exit(exitBadServer)
	}
	if deleteF.set && deleteF.val == 1 && !id.set {
		fmt.Fprintln(os.Stderr, "删除通知需同时传 --id")
		os.Exit(exitMissingKeys)
	}

	endpoint, err := buildURL(server.val)
	if err != nil {
		fmt.Fprintln(os.Stderr, err.Error())
		os.Exit(exitBadServer)
	}

	p := payload{}
	addIfNotEmpty(p, "title", title.val)
	addIfNotEmpty(p, "subtitle", subtitle.val)
	if markdown.set && strings.TrimSpace(markdown.val) != "" {
		addIfNotEmpty(p, "markdown", markdown.val)
	} else {
		addIfNotEmpty(p, "body", bodyF.val)
	}
	if deviceKey.set && strings.TrimSpace(deviceKey.val) != "" {
		addIfNotEmpty(p, "device_key", deviceKey.val)
	}
	if deviceKeys.set && strings.TrimSpace(deviceKeys.val) != "" {
		if arr, err := parseDeviceKeys(deviceKeys.val); err == nil && len(arr) > 0 {
			addIfNotEmpty(p, "device_keys", arr)
		}
	}
	if level.set {
		addIfNotEmpty(p, "level", level.val)
	}
	p["volume"] = volume.val
	addIfNotEmpty(p, "badge", badge.val)
	if call.set && call.val == 1 {
		p["call"] = 1
	}
	if autoCopy.set && autoCopy.val == 1 {
		p["autoCopy"] = 1
	}
	addIfNotEmpty(p, "copy", copyF.val)
	addIfNotEmpty(p, "sound", sound.val)
	addIfNotEmpty(p, "icon", icon.val)
	addIfNotEmpty(p, "image", image.val)
	addIfNotEmpty(p, "group", group.val)
	addIfNotEmpty(p, "ciphertext", ciphertext.val)
	if isArchive.set && isArchive.val == 1 {
		p["isArchive"] = 1
	}
	addIfNotEmpty(p, "url", urlF.val)
	addIfNotEmpty(p, "action", action.val)
	addIfNotEmpty(p, "id", id.val)
	if deleteF.set && deleteF.val == 1 {
		p["delete"] = 1
	}

	body, err := json.Marshal(p)
	if err != nil {
		fmt.Fprintln(os.Stderr, err.Error())
		os.Exit(exitBadJSON)
	}

	client := getClient()
	resp, _, err := postWithRetry(client, endpoint, body, verbose)
	if err != nil {
		fmt.Fprintln(os.Stderr, "推送失败:", err.Error())
		os.Exit(exitHTTPFailure)
	}
	if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusCreated {
		fmt.Fprintf(os.Stderr, "推送失败: HTTP 状态码 %d\n", resp.StatusCode)
		os.Exit(exitHTTPFailure)
	}

	fmt.Println("推送成功")
}

