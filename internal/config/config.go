package config

import (
    "encoding/json"
    "fmt"
    "os"
    "time"
)

// Config is the root configuration for the application.
type Config struct {
    HTTP        HTTPConfig        `json:"http"`
    Scheduler   SchedulerConfig   `json:"scheduler"`
    Storage     StorageConfig     `json:"storage"`
    Publishers  PublishersConfig  `json:"publishers"`
    Targets     []TargetConfig    `json:"targets"`
}

type HTTPConfig struct {
    TimeoutSeconds int               `json:"timeout_seconds"`
    UserAgent      string            `json:"user_agent"`
    Headers        map[string]string `json:"headers"`
}

type SchedulerConfig struct {
    Cron string `json:"cron"`
}

type StorageConfig struct {
    BoltPath string `json:"bolt_path"`
}

type PublishersConfig struct {
    Console ConsolePublisherConfig `json:"console"`
    Webhook WebhookPublisherConfig `json:"webhook"`
    XHS     XHSPublisherConfig     `json:"xhs"`
}

type ConsolePublisherConfig struct {
    Enabled bool `json:"enabled"`
}

type WebhookPublisherConfig struct {
    Enabled   bool              `json:"enabled"`
    URL       string            `json:"url"`
    Headers   map[string]string `json:"headers"`
    TimeoutMs int               `json:"timeout_ms"`
}

type XHSPublisherConfig struct {
    Enabled       bool   `json:"enabled"`
    AppKey        string `json:"app_key"`
    AppSecret     string `json:"app_secret"`
    AccessToken   string `json:"access_token"`
    NoteTemplate  string `json:"note_template"`
    ImageDir      string `json:"image_dir"`
    PublishDraft  bool   `json:"publish_draft"`
}

type TargetConfig struct {
    Name string `json:"name"`
    Type string `json:"type"` // "rss" or "html"
    URL  string `json:"url"`

    HTML HTMLSelectorConfig `json:"html"`
}

type HTMLSelectorConfig struct {
    ItemSelector        string `json:"item_selector"`
    LinkSelector        string `json:"link_selector"`
    TitleSelector       string `json:"title_selector"`
    TimeSelector        string `json:"time_selector"`
    TimeLayout          string `json:"time_layout"`
    ContentSelector     string `json:"content_selector"`
    AbsoluteLinkBase    string `json:"absolute_link_base"`
    FetchItemContent    bool   `json:"fetch_item_content"`
}

// Load reads configuration from a JSON file. If path is empty, it tries env CONFIG_PATH then default path.
func Load(path string) (*Config, error) {
    resolved := path
    if resolved == "" {
        if env := os.Getenv("CONFIG_PATH"); env != "" {
            resolved = env
        } else {
            resolved = "./config/config.json"
        }
    }
    data, err := os.ReadFile(resolved)
    if err != nil {
        return nil, fmt.Errorf("read config: %w", err)
    }
    var cfg Config
    if err := json.Unmarshal(data, &cfg); err != nil {
        return nil, fmt.Errorf("parse config: %w", err)
    }

    if cfg.HTTP.TimeoutSeconds <= 0 {
        cfg.HTTP.TimeoutSeconds = 15
    }
    if cfg.Scheduler.Cron == "" {
        cfg.Scheduler.Cron = "@every 10m"
    }
    if cfg.Publishers.Webhook.TimeoutMs <= 0 {
        cfg.Publishers.Webhook.TimeoutMs = 5000
    }
    if cfg.Storage.BoltPath == "" {
        cfg.Storage.BoltPath = "./data/app.db"
    }

    return &cfg, nil
}

// NowMs convenience to get current millis
func NowMs() int64 { return time.Now().UnixMilli() }