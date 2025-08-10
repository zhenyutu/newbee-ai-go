package scheduler

import (
    "context"
    "fmt"

    "github.com/robfig/cron/v3"

    "gov-crawler-xhs/internal/model"
)

type CrawlFunc func(ctx context.Context) ([]*model.Announcement, error)

type PublishFunc func(a *model.Announcement) error

type Scheduler struct {
    cron    *cron.Cron
    entryID cron.EntryID
}

func New() *Scheduler { return &Scheduler{cron: cron.New()} }

func (s *Scheduler) Start() { s.cron.Start() }

func (s *Scheduler) Stop() { s.cron.Stop() }

func (s *Scheduler) AddJob(spec string, job func()) error {
    id, err := s.cron.AddFunc(spec, job)
    if err != nil { return err }
    s.entryID = id
    return nil
}

func RunCrawlAndPublish(ctx context.Context, crawl CrawlFunc, publishers []PublishFunc) error {
    items, err := crawl(ctx)
    if err != nil { return err }
    for _, item := range items {
        for _, p := range publishers {
            if err := p(item); err != nil {
                fmt.Printf("publisher error: %v\n", err)
            }
        }
    }
    return nil
}