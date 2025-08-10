package crawler

import (
    "time"

    "github.com/mmcdole/gofeed"

    "gov-crawler-xhs/internal/model"
)

type RSSCrawler struct {
    sourceName string
    sourceURL  string
}

func NewRSSCrawler(name, url string) *RSSCrawler {
    return &RSSCrawler{sourceName: name, sourceURL: url}
}

func (c *RSSCrawler) Fetch() ([]*model.Announcement, error) {
    parser := gofeed.NewParser()
    feed, err := parser.ParseURL(c.sourceURL)
    if err != nil { return nil, err }
    announcements := make([]*model.Announcement, 0, len(feed.Items))
    for _, item := range feed.Items {
        pubTime := time.Now()
        if item.PublishedParsed != nil { pubTime = *item.PublishedParsed }
        ann := &model.Announcement{
            ID:           item.GUID,
            SourceName:   c.sourceName,
            SourceURL:    c.sourceURL,
            URL:          firstNonEmpty(item.Link, item.GUID),
            Title:        item.Title,
            ContentHTML:  firstNonEmpty(item.Content, item.Description),
            ContentText:  firstNonEmpty(item.Description, item.Title),
            PublishedAt:  pubTime,
            DiscoveredAt: time.Now(),
        }
        ann.ComputeContentHash()
        announcements = append(announcements, ann)
    }
    return announcements, nil
}

func firstNonEmpty(values ...string) string {
    for _, v := range values { if v != "" { return v } }
    return ""
}