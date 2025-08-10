package crawler

import (
    "errors"
    "io"
    "net/http"
    "time"
)

type HTTPClient struct {
    client    *http.Client
    userAgent string
    headers   map[string]string
}

func NewHTTPClient(timeout time.Duration, userAgent string, headers map[string]string) *HTTPClient {
    return &HTTPClient{
        client: &http.Client{Timeout: timeout},
        userAgent: userAgent,
        headers: headers,
    }
}

func (c *HTTPClient) Get(url string) ([]byte, int, error) {
    if c == nil || c.client == nil { return nil, 0, errors.New("http client not initialized") }

    req, err := http.NewRequest(http.MethodGet, url, nil)
    if err != nil { return nil, 0, err }
    if c.userAgent != "" { req.Header.Set("User-Agent", c.userAgent) }
    for k, v := range c.headers { req.Header.Set(k, v) }

    var lastErr error
    for attempt := 0; attempt < 3; attempt++ {
        resp, err := c.client.Do(req)
        if err != nil { lastErr = err; time.Sleep(time.Duration(attempt+1) * 300 * time.Millisecond); continue }
        defer resp.Body.Close()
        body, err := io.ReadAll(resp.Body)
        if err != nil { return nil, resp.StatusCode, err }
        if resp.StatusCode >= 200 && resp.StatusCode < 300 {
            return body, resp.StatusCode, nil
        }
        lastErr = errors.New(resp.Status)
        time.Sleep(time.Duration(attempt+1) * 300 * time.Millisecond)
    }
    return nil, 0, lastErr
}