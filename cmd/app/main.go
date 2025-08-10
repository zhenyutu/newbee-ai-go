package main

import (
    "context"
    "flag"
    "fmt"
    "log"
    "os"
    "os/signal"
    "syscall"
    "time"

    "gov-crawler-xhs/internal/config"
    "gov-crawler-xhs/internal/crawler"
    "gov-crawler-xhs/internal/model"
    "gov-crawler-xhs/internal/publisher"
    "gov-crawler-xhs/internal/scheduler"
    "gov-crawler-xhs/internal/storage"
)

func main() {
    var cfgPath string
    var runOnce bool
    flag.StringVar(&cfgPath, "config", "", "path to config.json (optional; defaults to CONFIG_PATH env or ./config/config.json)")
    flag.BoolVar(&runOnce, "once", false, "run crawl+publish once and exit")
    flag.Parse()

    cfg, err := config.Load(cfgPath)
    if err != nil { log.Fatalf("load config: %v", err) }

    if err := os.MkdirAll("./data", 0o755); err != nil { log.Fatalf("mkdir data: %v", err) }

    store, err := storage.OpenBolt(cfg.Storage.BoltPath)
    if err != nil { log.Fatalf("open storage: %v", err) }
    defer store.Close()

    httpClient := crawler.NewHTTPClient(time.Duration(cfg.HTTP.TimeoutSeconds)*time.Second, cfg.HTTP.UserAgent, cfg.HTTP.Headers)

    // Build crawl functions per target
    crawlFns := make([]func(ctx context.Context) ([]*model.Announcement, error), 0)
    for _, t := range cfg.Targets {
        target := t // capture
        switch target.Type {
        case "rss":
            rc := crawler.NewRSSCrawler(target.Name, target.URL)
            crawlFns = append(crawlFns, func(ctx context.Context) ([]*model.Announcement, error) {
                return rc.Fetch()
            })
        case "html":
            hc := crawler.NewHTMLCrawler(target.Name, target.URL, target.HTML, httpClient)
            crawlFns = append(crawlFns, func(ctx context.Context) ([]*model.Announcement, error) {
                return hc.Fetch()
            })
        default:
            log.Printf("unknown target type: %s", target.Type)
        }
    }

    // Build publishers
    var pubs []publisher.Publisher
    if cfg.Publishers.Console.Enabled { pubs = append(pubs, &publisher.ConsolePublisher{}) }
    if cfg.Publishers.Webhook.Enabled { pubs = append(pubs, publisher.NewWebhookPublisher(cfg.Publishers.Webhook)) }
    if cfg.Publishers.XHS.Enabled { pubs = append(pubs, publisher.NewXHSPublisher(cfg.Publishers.XHS)) }

    // Wrap publish with storage dedup
    publishFuncs := make([]scheduler.PublishFunc, 0, len(pubs))
    for _, p := range pubs {
        pub := p // capture
        publishFuncs = append(publishFuncs, func(a *model.Announcement) error {
            if a.ContentHash == "" { a.ComputeContentHash() }
            seen, err := store.HasSeen(a.ContentHash)
            if err != nil { return err }
            if seen { return nil }
            if err := pub.Publish(a); err != nil { return err }
            if err := store.MarkSeen(a.ContentHash); err != nil { return err }
            if err := store.SaveAnnouncement(a); err != nil { return err }
            fmt.Printf("published via %s: %s\n", pub.Name(), a.Title)
            return nil
        })
    }

    // Define combined crawl job
    crawlJob := func(ctx context.Context) ([]*model.Announcement, error) {
        var all []*model.Announcement
        for _, fn := range crawlFns {
            items, err := fn(ctx)
            if err != nil { log.Printf("crawl error: %v", err); continue }
            all = append(all, items...)
        }
        return all, nil
    }

    // Run once at startup
    if err := scheduler.RunCrawlAndPublish(context.Background(), crawlJob, publishFuncs); err != nil {
        log.Printf("initial run error: %v", err)
    }
    if runOnce {
        return
    }

    sched := scheduler.New()
    if err := sched.AddJob(cfg.Scheduler.Cron, func() {
        if err := scheduler.RunCrawlAndPublish(context.Background(), crawlJob, publishFuncs); err != nil {
            log.Printf("run error: %v", err)
        }
    }); err != nil { log.Fatalf("schedule: %v", err) }

    sched.Start()
    defer sched.Stop()

    // Wait for termination
    sig := make(chan os.Signal, 1)
    signal.Notify(sig, syscall.SIGINT, syscall.SIGTERM)
    <-sig
    fmt.Println("shutting down...")
}