package tikwm

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/pkg/errors"
	"golang.org/x/time/rate"
)

func NewClient(host string) *Client {
	return &Client{
		host: host,
		client: http.Client{
			Timeout: 30 * time.Second,
		},
		// tikwm is a free public service, keep the request rate polite
		rateLimiter: rate.NewLimiter(1, 1),
	}
}

type Client struct {
	host        string
	client      http.Client
	rateLimiter *rate.Limiter
}

func (c *Client) GetVideo(ctx context.Context, link string) (*Response, error) {
	query := url.Values{}
	query.Add("url", link)
	query.Add("hd", "1")

	requestURL := fmt.Sprintf("https://%s/api/?%s", c.host, query.Encode())

	if err := c.rateLimiter.Wait(ctx); err != nil {
		return nil, errors.Wrap(err, "rate limiter")
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, requestURL, nil)
	if err != nil {
		return nil, errors.Wrapf(err, "error while creating request: %s", requestURL)
	}
	req.Header.Set("Accept", "application/json")
	req.Header.Set("User-Agent", "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/131.0.0.0 Safari/537.36")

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

	var video Response
	if err := json.Unmarshal(body, &video); err != nil {
		return nil, errors.Wrap(err, "unmarshal error")
	}

	if video.Code != 0 {
		return nil, errors.Errorf("tikwm error: code %d, message: %s", video.Code, video.Msg)
	}

	if video.Data == nil {
		return nil, errors.New("tikwm error: empty data")
	}

	return &video, nil
}
