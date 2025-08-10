package crawler

import (
    "bytes"
    "net/url"
    "strings"
    "time"

    "github.com/PuerkitoBio/goquery"

    "gov-crawler-xhs/internal/config"
    "gov-crawler-xhs/internal/model"
)

type HTMLCrawler struct {
    sourceName string
    pageURL    string
    sel        config.HTMLSelectorConfig
    http       *HTTPClient
}

func NewHTMLCrawler(name, pageURL string, sel config.HTMLSelectorConfig, httpClient *HTTPClient) *HTMLCrawler {
    return &HTMLCrawler{sourceName: name, pageURL: pageURL, sel: sel, http: httpClient}
}

func (c *HTMLCrawler) Fetch() ([]*model.Announcement, error) {
    body, _, err := c.http.Get(c.pageURL)
    if err != nil { return nil, err }
    doc, err := goquery.NewDocumentFromReader(bytes.NewReader(body))
    if err != nil { return nil, err }

    var items []*model.Announcement
    doc.Find(c.sel.ItemSelector).Each(func(i int, s *goquery.Selection) {
        title := strings.TrimSpace(s.Find(c.sel.TitleSelector).First().Text())
        link, _ := s.Find(c.sel.LinkSelector).First().Attr("href")
        absLink := resolveLink(c.pageURL, c.sel.AbsoluteLinkBase, link)
        pubTime := time.Now()
        if ts := strings.TrimSpace(s.Find(c.sel.TimeSelector).First().Text()); ts != "" && c.sel.TimeLayout != "" {
            if t, err := time.ParseInLocation(c.sel.TimeLayout, ts, time.Local); err == nil { pubTime = t }
        }

        contentHTML := ""
        contentText := ""
        if c.sel.FetchItemContent && c.sel.ContentSelector != "" && absLink != "" {
            if b, _, err := c.http.Get(absLink); err == nil {
                if dd, err := goquery.NewDocumentFromReader(bytes.NewReader(b)); err == nil {
                    htmlSel := dd.Find(c.sel.ContentSelector).First()
                    if html, err := htmlSel.Html(); err == nil { contentHTML = html }
                    contentText = strings.TrimSpace(htmlSel.Text())
                }
            }
        }

        ann := &model.Announcement{
            ID:           absLink,
            SourceName:   c.sourceName,
            SourceURL:    c.pageURL,
            URL:          absLink,
            Title:        title,
            ContentHTML:  contentHTML,
            ContentText:  contentText,
            PublishedAt:  pubTime,
            DiscoveredAt: time.Now(),
        }
        ann.ComputeContentHash()
        items = append(items, ann)
    })

    return items, nil
}

func resolveLink(pageURL, base, link string) string {
    if link == "" { return "" }
    if strings.HasPrefix(link, "http://") || strings.HasPrefix(link, "https://") { return link }
    if base != "" {
        u, err := url.Parse(base)
        if err == nil {
            ref, err := url.Parse(link)
            if err == nil { return u.ResolveReference(ref).String() }
        }
    }
    u, err := url.Parse(pageURL)
    if err != nil { return link }
    ref, err := url.Parse(link)
    if err != nil { return link }
    return u.ResolveReference(ref).String()
}