package fxtwitter

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/pkg/errors"
)

func NewClient(host string) *Client {
	return &Client{
		host: host,
		client: http.Client{
			Timeout: 20 * time.Second,
		},
	}
}

type Client struct {
	host   string
	client http.Client
}

func (c *Client) GetTweet(ctx context.Context, id string) (*Response, error) {
	requestURL := fmt.Sprintf("https://%s/2/status/%s", c.host, id)

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, requestURL, nil)
	if err != nil {
		return nil, errors.Wrapf(err, "error while creating request: %s", requestURL)
	}
	req.Header.Set("Accept", "application/json")
	req.Header.Set("User-Agent", "twitter-preview-tg-bot")

	resp, err := c.client.Do(req)
	if err != nil {
		return nil, errors.Wrapf(err, "error while making request: %s", requestURL)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, errors.Wrapf(err, "error while reading response %s body", requestURL)
	}

	if resp.StatusCode != http.StatusOK {
		return nil, errors.Errorf("error while making request: %s, status: %s, body: %s",
			requestURL, resp.Status, strings.TrimSpace(string(body)))
	}

	var tweet Response
	if err := json.Unmarshal(body, &tweet); err != nil {
		return nil, errors.Wrap(err, "unmarshal error")
	}

	if tweet.Status == nil {
		return nil, errors.Errorf("tweet is empty in response: code %d, message: %s", tweet.Code, tweet.Message)
	}

	return &tweet, nil
}
