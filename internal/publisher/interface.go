package publisher

import (
    "bytes"
    "encoding/json"
    "fmt"
    "net/http"
    "os"
    "strings"
    "time"

    "gov-crawler-xhs/internal/config"
    "gov-crawler-xhs/internal/model"
)

type Publisher interface {
    Publish(a *model.Announcement) error
    Name() string
}

type ConsolePublisher struct{}

func (c *ConsolePublisher) Publish(a *model.Announcement) error {
    b, _ := json.MarshalIndent(a, "", "  ")
    fmt.Println(string(b))
    return nil
}
func (c *ConsolePublisher) Name() string { return "console" }

type WebhookPublisher struct {
    url     string
    headers map[string]string
    client  *http.Client
}

func NewWebhookPublisher(cfg config.WebhookPublisherConfig) *WebhookPublisher {
    timeout := time.Duration(cfg.TimeoutMs) * time.Millisecond
    if timeout <= 0 { timeout = 5 * time.Second }
    return &WebhookPublisher{
        url:     cfg.URL,
        headers: cfg.Headers,
        client:  &http.Client{Timeout: timeout},
    }
}

func (w *WebhookPublisher) Publish(a *model.Announcement) error {
    if w.url == "" { return fmt.Errorf("webhook url not configured") }
    body, _ := json.Marshal(a)
    req, err := http.NewRequest(http.MethodPost, w.url, bytes.NewReader(body))
    if err != nil { return err }
    req.Header.Set("Content-Type", "application/json")
    for k, v := range w.headers { req.Header.Set(k, v) }
    resp, err := w.client.Do(req)
    if err != nil { return err }
    defer resp.Body.Close()
    if resp.StatusCode < 200 || resp.StatusCode >= 300 {
        return fmt.Errorf("webhook status: %s", resp.Status)
    }
    return nil
}

func (w *WebhookPublisher) Name() string { return "webhook" }

// XHSPublisher is a placeholder for Xiaohongshu (RED) publishing. Real posting requires official API credentials or automation.
type XHSPublisher struct {
    cfg config.XHSPublisherConfig
}

func NewXHSPublisher(cfg config.XHSPublisherConfig) *XHSPublisher {
    return &XHSPublisher{cfg: cfg}
}

func (x *XHSPublisher) Publish(a *model.Announcement) error {
    if !x.cfg.Enabled { return nil }
    if x.cfg.AppKey == "" || x.cfg.AccessToken == "" {
        // Soft fail to avoid crashing; log to stdout as a dry-run
        fmt.Fprintf(os.Stderr, "[XHS placeholder] Missing credentials. Would publish: %s - %s\n", a.Title, a.URL)
        return nil
    }
    // Placeholder: Construct a note content using template; real API integration should be implemented here.
    content := x.buildNoteContent(a)
    fmt.Fprintf(os.Stdout, "[XHS placeholder] Publish note: %s\n", content)
    return nil
}

func (x *XHSPublisher) Name() string { return "xhs" }

func (x *XHSPublisher) buildNoteContent(a *model.Announcement) string {
    tpl := strings.TrimSpace(x.cfg.NoteTemplate)
    if tpl == "" {
        tpl = "【政府公告】{{.Title}}\n发布时间：{{.Time}}\n来源：{{.Source}}\n链接：{{.URL}}\n摘要：{{.Summary}}"
    }
    summary := a.ContentText
    if len(summary) > 180 { summary = summary[:180] + "…" }
    // naive templating
    result := strings.ReplaceAll(tpl, "{{.Title}}", a.Title)
    result = strings.ReplaceAll(result, "{{.Time}}", a.PublishedAt.Format("2006-01-02 15:04"))
    result = strings.ReplaceAll(result, "{{.Source}}", a.SourceName)
    result = strings.ReplaceAll(result, "{{.URL}}", a.URL)
    result = strings.ReplaceAll(result, "{{.Summary}}", summary)
    return result
}