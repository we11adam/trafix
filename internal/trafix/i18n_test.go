package trafix

import (
	"context"
	"strings"
	"testing"
)

func TestDetectLanguageUsesChineseLocale(t *testing.T) {
	language := DetectLanguage(mapEnv(map[string]string{
		"LANG": "zh_CN.UTF-8",
	}))

	if language != LanguageChinese {
		t.Fatalf("expected Chinese, got %s", language)
	}
}

func TestDetectLanguageDefaultsToEnglish(t *testing.T) {
	language := DetectLanguage(mapEnv(map[string]string{
		"LANG": "en_US.UTF-8",
	}))

	if language != LanguageEnglish {
		t.Fatalf("expected English, got %s", language)
	}
}

func TestDetectLanguageHonorsLocalePrecedence(t *testing.T) {
	language := DetectLanguage(mapEnv(map[string]string{
		"LC_ALL": "en_US.UTF-8",
		"LANG":   "zh_CN.UTF-8",
	}))

	if language != LanguageEnglish {
		t.Fatalf("expected LC_ALL to take precedence, got %s", language)
	}
}

func TestRunChineseDryRunDefaultsToNo(t *testing.T) {
	client := &fakeClient{
		torrents: []Torrent{{Hash: "hash", Name: "dry"}},
		trackers: map[string][]Tracker{
			"hash": {{URL: "udp://old.example:80/announce"}},
		},
	}

	var out strings.Builder
	err := Run(context.Background(), Options{
		Old:       "old.example",
		New:       "new.example",
		CachePath: testCachePath(t),
		Language:  LanguageChinese,
		In:        strings.NewReader("\n"),
		Out:       &out,
	}, client)
	if err != nil {
		t.Fatal(err)
	}

	output := out.String()
	if !strings.Contains(output, "正在登录 qBittorrent...") {
		t.Fatalf("output missing Chinese login progress: %s", output)
	}
	if !strings.Contains(output, "正在读取种子列表...") {
		t.Fatalf("output missing Chinese fetch progress: %s", output)
	}
	if !strings.Contains(output, "正在扫描 Tracker: 1/1 个种子") {
		t.Fatalf("output missing Chinese scan progress: %s", output)
	}
	if !strings.Contains(output, "模式: 预览") {
		t.Fatalf("output missing Chinese mode: %s", output)
	}
	if !strings.Contains(output, "是否应用这些修改？[y/N，默认 N]: ") {
		t.Fatalf("output missing Chinese prompt: %s", output)
	}
	if !strings.Contains(output, "没有应用任何修改。") {
		t.Fatalf("output missing Chinese default-no result: %s", output)
	}
	if len(client.edits) != 0 {
		t.Fatalf("expected no edits, got %d", len(client.edits))
	}
}

func TestRunChineseExecutePrintsSummary(t *testing.T) {
	client := &fakeClient{
		torrents: []Torrent{{Hash: "hash", Name: "execute"}},
		trackers: map[string][]Tracker{
			"hash": {{URL: "udp://old.example:80/announce"}},
		},
	}

	var out strings.Builder
	err := Run(context.Background(), Options{
		Old:       "old.example",
		New:       "new.example",
		Execute:   true,
		CachePath: testCachePath(t),
		Language:  LanguageChinese,
		Out:       &out,
	}, client)
	if err != nil {
		t.Fatal(err)
	}

	output := out.String()
	if !strings.Contains(output, "执行统计:") {
		t.Fatalf("output missing Chinese execution summary: %s", output)
	}
	if !strings.Contains(output, "尝试修改: 1") ||
		!strings.Contains(output, "成功修改: 1") ||
		!strings.Contains(output, "已跳过: 0") {
		t.Fatalf("output missing Chinese execution summary counts: %s", output)
	}
}

func mapEnv(values map[string]string) func(string) string {
	return func(name string) string {
		return values[name]
	}
}
