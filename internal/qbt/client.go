package qbt

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/cookiejar"
	"net/url"
	"strings"
	"time"
)

type Client struct {
	base     *url.URL
	username string
	password string
	http     *http.Client
}

type Torrent struct {
	Hash string `json:"hash"`
	Name string `json:"name"`
}

type Tracker struct {
	URL string `json:"url"`
}

func NewClient(host, username, password string, timeout time.Duration) (*Client, error) {
	if strings.TrimSpace(host) == "" {
		return nil, fmt.Errorf("host cannot be empty")
	}
	if !strings.Contains(host, "://") {
		host = "http://" + host
	}

	base, err := url.Parse(host)
	if err != nil {
		return nil, fmt.Errorf("parse host: %w", err)
	}
	if base.Scheme == "" || base.Host == "" {
		return nil, fmt.Errorf("host must include a scheme and hostname")
	}

	jar, err := cookiejar.New(nil)
	if err != nil {
		return nil, fmt.Errorf("create cookie jar: %w", err)
	}

	return &Client{
		base:     base,
		username: username,
		password: password,
		http: &http.Client{
			Jar:     jar,
			Timeout: timeout,
		},
	}, nil
}

func (c *Client) Login(ctx context.Context) error {
	form := url.Values{
		"username": {c.username},
		"password": {c.password},
	}

	body, err := c.postForm(ctx, "/api/v2/auth/login", form)
	if err != nil {
		return err
	}
	if strings.TrimSpace(string(body)) != "Ok." {
		return fmt.Errorf("login failed: %s", strings.TrimSpace(string(body)))
	}
	return nil
}

func (c *Client) Torrents(ctx context.Context) ([]Torrent, error) {
	var torrents []Torrent
	if err := c.getJSON(ctx, "/api/v2/torrents/info", nil, &torrents); err != nil {
		return nil, err
	}
	return torrents, nil
}

func (c *Client) Trackers(ctx context.Context, hash string) ([]Tracker, error) {
	var trackers []Tracker
	query := url.Values{"hash": {hash}}
	if err := c.getJSON(ctx, "/api/v2/torrents/trackers", query, &trackers); err != nil {
		return nil, err
	}
	return trackers, nil
}

func (c *Client) EditTracker(ctx context.Context, hash, originalURL, newURL string) error {
	form := url.Values{
		"hash":    {hash},
		"origUrl": {originalURL},
		"newUrl":  {newURL},
	}
	_, err := c.postForm(ctx, "/api/v2/torrents/editTracker", form)
	return err
}

func (c *Client) getJSON(ctx context.Context, apiPath string, query url.Values, target any) error {
	u := c.endpoint(apiPath)
	u.RawQuery = query.Encode()

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u.String(), nil)
	if err != nil {
		return err
	}
	req.Header.Set("Accept", "application/json")

	resp, err := c.http.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode < http.StatusOK || resp.StatusCode >= http.StatusMultipleChoices {
		return fmt.Errorf("GET %s: %s: %s", apiPath, resp.Status, readSmall(resp.Body))
	}
	if err := json.NewDecoder(resp.Body).Decode(target); err != nil {
		return fmt.Errorf("decode %s: %w", apiPath, err)
	}
	return nil
}

func (c *Client) postForm(ctx context.Context, apiPath string, form url.Values) ([]byte, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.endpoint(apiPath).String(), strings.NewReader(form.Encode()))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set("Referer", c.base.String())

	resp, err := c.http.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}
	if resp.StatusCode < http.StatusOK || resp.StatusCode >= http.StatusMultipleChoices {
		return nil, fmt.Errorf("POST %s: %s: %s", apiPath, resp.Status, strings.TrimSpace(string(body)))
	}
	return body, nil
}

func (c *Client) endpoint(apiPath string) *url.URL {
	u := *c.base
	u.RawQuery = ""
	u.Fragment = ""

	prefix := strings.TrimRight(u.Path, "/")
	if prefix == "" {
		u.Path = apiPath
	} else {
		u.Path = prefix + apiPath
	}
	return &u
}

func readSmall(r io.Reader) string {
	body, err := io.ReadAll(io.LimitReader(r, 4096))
	if err != nil {
		return err.Error()
	}
	return strings.TrimSpace(string(body))
}
