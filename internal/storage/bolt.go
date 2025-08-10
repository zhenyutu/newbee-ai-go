package storage

import (
    "encoding/json"
    "errors"
    "fmt"
    "time"

    bolt "go.etcd.io/bbolt"

    "gov-crawler-xhs/internal/model"
)

type BoltStorage struct {
    db *bolt.DB
}

var (
    bucketSeen         = []byte("seen")
    bucketAnnouncements = []byte("announcements")
)

func OpenBolt(path string) (*BoltStorage, error) {
    db, err := bolt.Open(path, 0o600, &bolt.Options{Timeout: 2 * time.Second})
    if err != nil {
        return nil, fmt.Errorf("open bolt: %w", err)
    }
    if err := db.Update(func(tx *bolt.Tx) error {
        if _, err := tx.CreateBucketIfNotExists(bucketSeen); err != nil {
            return err
        }
        if _, err := tx.CreateBucketIfNotExists(bucketAnnouncements); err != nil {
            return err
        }
        return nil
    }); err != nil {
        _ = db.Close()
        return nil, err
    }
    return &BoltStorage{db: db}, nil
}

func (s *BoltStorage) Close() error { return s.db.Close() }

func (s *BoltStorage) HasSeen(hash string) (bool, error) {
    if hash == "" { return false, errors.New("empty hash") }
    var exists bool
    err := s.db.View(func(tx *bolt.Tx) error {
        b := tx.Bucket(bucketSeen)
        if b.Get([]byte(hash)) != nil { exists = true }
        return nil
    })
    return exists, err
}

func (s *BoltStorage) MarkSeen(hash string) error {
    if hash == "" { return errors.New("empty hash") }
    return s.db.Update(func(tx *bolt.Tx) error {
        b := tx.Bucket(bucketSeen)
        return b.Put([]byte(hash), []byte(time.Now().Format(time.RFC3339Nano)))
    })
}

func (s *BoltStorage) SaveAnnouncement(a *model.Announcement) error {
    if a == nil { return errors.New("nil announcement") }
    if a.ContentHash == "" { a.ComputeContentHash() }
    data, err := json.Marshal(a)
    if err != nil { return err }
    key := []byte(a.ContentHash)
    return s.db.Update(func(tx *bolt.Tx) error {
        b := tx.Bucket(bucketAnnouncements)
        return b.Put(key, data)
    })
}