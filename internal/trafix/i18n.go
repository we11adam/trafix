package trafix

import "strings"

type Language string

const (
	LanguageEnglish Language = "en"
	LanguageChinese Language = "zh"
)

type Text struct {
	UsageHeader       string
	ErrorPrefix       string
	HostFlag          string
	UserFlag          string
	PassFlag          string
	ExecuteFlag       string
	CacheFlag         string
	TimeoutFlag       string
	OldFlag           string
	NewFlag           string
	UnexpectedArgs    string
	OldRequired       string
	OldEmpty          string
	NewRequired       string
	Mode              string
	ModeDryRun        string
	ModeExecute       string
	TorrentsScanned   string
	TrackersScanned   string
	Changes           string
	Skipped           string
	SkipLabel         string
	DryRunLabel       string
	ExecuteLabel      string
	DoneLabel         string
	DuplicateTracker  string
	UnnamedTorrent    string
	NoChangesToApply  string
	ConfirmPrompt     string
	NoChangesApplied  string
	ExecutingChanges  string
	ExecutionSummary  string
	AttemptedChanges  string
	AppliedChanges    string
	ProgressLogin     string
	ProgressFetch     string
	ProgressLoaded    string
	ProgressScanning  string
	ProgressUnit      string
	CacheRead         string
	CacheWrite        string
	CacheUpdated      string
	EditTrackerError  string
	ListTrackersError string
	OldCannotBeEmpty  string
}

func DetectLanguage(getenv func(string) string) Language {
	for _, name := range []string{"LC_ALL", "LC_MESSAGES", "LANG", "LANGUAGE"} {
		value := strings.TrimSpace(getenv(name))
		if value == "" {
			continue
		}
		if isChineseLocale(value) {
			return LanguageChinese
		}
		return LanguageEnglish
	}
	return LanguageEnglish
}

func TextFor(language Language) Text {
	if language == LanguageChinese {
		return Text{
			UsageHeader:       "用法: trafix [选项]\n",
			ErrorPrefix:       "错误:",
			HostFlag:          "qBittorrent Web UI 地址",
			UserFlag:          "qBittorrent Web UI 用户名",
			PassFlag:          "qBittorrent Web UI 密码",
			ExecuteFlag:       "不进行交互确认，直接应用修改",
			CacheFlag:         "从 cache 读取种子和 Tracker 快照，不重新扫描 qBittorrent",
			TimeoutFlag:       "HTTP 请求超时时间",
			OldFlag:           "要替换的旧 Tracker URL 片段",
			NewFlag:           "新的 Tracker URL 片段",
			UnexpectedArgs:    "不支持的位置参数",
			OldRequired:       "--old 是必填参数",
			OldEmpty:          "--old 不能为空",
			NewRequired:       "--new 是必填参数",
			Mode:              "模式",
			ModeDryRun:        "预览",
			ModeExecute:       "执行",
			TorrentsScanned:   "已扫描种子",
			TrackersScanned:   "已扫描 Tracker",
			Changes:           "可修改",
			Skipped:           "已跳过",
			SkipLabel:         "跳过",
			DryRunLabel:       "预览",
			ExecuteLabel:      "执行",
			DoneLabel:         "完成",
			DuplicateTracker:  "此种子的目标 Tracker URL 已存在",
			UnnamedTorrent:    "(未命名种子)",
			NoChangesToApply:  "没有可应用的修改。",
			ConfirmPrompt:     "\n是否应用这些修改？[y/N，默认 N]: ",
			NoChangesApplied:  "没有应用任何修改。",
			ExecutingChanges:  "\n正在应用修改...",
			ExecutionSummary:  "执行统计",
			AttemptedChanges:  "尝试修改",
			AppliedChanges:    "成功修改",
			ProgressLogin:     "正在登录 qBittorrent...",
			ProgressFetch:     "正在读取种子列表...",
			ProgressLoaded:    "已读取种子",
			ProgressScanning:  "正在扫描 Tracker",
			ProgressUnit:      "个种子",
			CacheRead:         "正在读取 cache",
			CacheWrite:        "正在写入 cache",
			CacheUpdated:      "cache 已更新",
			EditTrackerError:  "修改 Tracker 失败:",
			ListTrackersError: "读取 Tracker 失败:",
			OldCannotBeEmpty:  "old 不能为空",
		}
	}

	return Text{
		UsageHeader:       "Usage: trafix [options]\n",
		ErrorPrefix:       "error:",
		HostFlag:          "qBittorrent Web UI host",
		UserFlag:          "qBittorrent Web UI username",
		PassFlag:          "qBittorrent Web UI password",
		ExecuteFlag:       "apply changes without the interactive dry-run confirmation",
		CacheFlag:         "read torrent and tracker snapshot from cache instead of scanning qBittorrent",
		TimeoutFlag:       "HTTP request timeout",
		OldFlag:           "old tracker URL substring to replace",
		NewFlag:           "new tracker URL substring",
		UnexpectedArgs:    "unexpected positional arguments",
		OldRequired:       "--old is required",
		OldEmpty:          "--old cannot be empty",
		NewRequired:       "--new is required",
		Mode:              "Mode",
		ModeDryRun:        "dry-run",
		ModeExecute:       "execute",
		TorrentsScanned:   "Torrents scanned",
		TrackersScanned:   "Trackers scanned",
		Changes:           "Changes",
		Skipped:           "Skipped",
		SkipLabel:         "SKIP",
		DryRunLabel:       "DRY-RUN",
		ExecuteLabel:      "EXECUTE",
		DoneLabel:         "DONE",
		DuplicateTracker:  "new tracker URL already exists for this torrent",
		UnnamedTorrent:    "(unnamed torrent)",
		NoChangesToApply:  "No changes to apply.",
		ConfirmPrompt:     "\nApply these changes? [y/N]: ",
		NoChangesApplied:  "No changes applied.",
		ExecutingChanges:  "\nExecuting changes...",
		ExecutionSummary:  "Execution summary",
		AttemptedChanges:  "Attempted changes",
		AppliedChanges:    "Applied changes",
		ProgressLogin:     "Logging in to qBittorrent...",
		ProgressFetch:     "Fetching torrent list...",
		ProgressLoaded:    "Torrents loaded",
		ProgressScanning:  "Scanning trackers",
		ProgressUnit:      "torrents",
		CacheRead:         "Reading cache",
		CacheWrite:        "Writing cache",
		CacheUpdated:      "Cache updated",
		EditTrackerError:  "edit tracker for",
		ListTrackersError: "list trackers for",
		OldCannotBeEmpty:  "old cannot be empty",
	}
}

func isChineseLocale(value string) bool {
	value = strings.ToLower(value)
	for _, part := range strings.FieldsFunc(value, func(r rune) bool {
		return r == ':' || r == ',' || r == ';'
	}) {
		part = strings.TrimSpace(part)
		if part == "" {
			continue
		}
		if part == "zh" || strings.HasPrefix(part, "zh_") || strings.HasPrefix(part, "zh-") {
			return true
		}
	}
	return false
}
