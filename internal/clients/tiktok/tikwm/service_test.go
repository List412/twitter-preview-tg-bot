package tikwm

import (
	"context"
	"encoding/json"
	"testing"
	"time"

	"github.com/go-test/deep"
	"github.com/pkg/errors"

	"github.com/list412/twitter-preview-tg-bot/internal/events/telegram/tgTypes"
)

type clientMock struct {
	response *Response
	err      error
}

func (c clientMock) GetVideo(ctx context.Context, link string) (*Response, error) {
	return c.response, c.err
}

type mapperMock struct {
	tweet tgTypes.TweetThread
	err   error
}

func (m mapperMock) Map(response *Response) (tgTypes.TweetThread, error) {
	return m.tweet, m.err
}

const videoResponse = `{
	"code": 0,
	"msg": "success",
	"data": {
		"id": "7709308982023703821",
		"region": "US",
		"title": "Farewell Grand Theft Auto V #g#gtag#gta5g#grandtheftautovg#gtaviralf#fyp",
		"duration": 20,
		"play": "https://v16m.tiktokcdn-us.com/play.mp4",
		"wmplay": "https://v16m.tiktokcdn-us.com/wmplay.mp4",
		"hdplay": "https://v16-notes.tiktokcdn-us.com/hdplay.mp4",
		"size": 1694789,
		"wm_size": 1559212,
		"hd_size": 1509333,
		"play_count": 4435469,
		"digg_count": 597191,
		"comment_count": 2046,
		"share_count": 31511,
		"collect_count": 52639,
		"create_time": 1794963384,
		"author": {
			"id": "6897810469802755077",
			"unique_id": "tanartfact",
			"nickname": "Michael De Santa",
			"avatar": "https://p19-common-sign.tiktokcdn-us.com/avatar.jpeg"
		}
	}
}`

const slideshowResponse = `{
	"code": 0,
	"msg": "success",
	"data": {
		"id": "7709308982023703821",
		"title": "photo slideshow",
		"create_time": 1794963384,
		"play_count": 100,
		"digg_count": 10,
		"comment_count": 1,
		"share_count": 2,
		"images": [
			"https://p16-common-sign.tiktokcdn-us.com/1.jpeg",
			"https://p16-common-sign.tiktokcdn-us.com/2.jpeg"
		],
		"author": {
			"id": "1",
			"unique_id": "photoauthor",
			"nickname": "Photo Author"
		}
	}
}`

func TestMapVideo(t *testing.T) {
	response := &Response{}
	if err := json.Unmarshal([]byte(videoResponse), response); err != nil {
		t.Fatal(err)
	}

	got, err := Map(response)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	want := tgTypes.TweetThread{
		UserName: "Michael De Santa",
		UserId:   "tanartfact",
		Time:     time.Unix(1794963384, 0),
		Likes:    597191,
		Views:    "4435469",
		Replies:  2046,
		Retweets: 31511,
		Tweets: []tgTypes.TweetContent{
			{
				Text: "Farewell Grand Theft Auto V #g#gtag#gta5g#grandtheftautovg#gtaviralf#fyp",
				Media: tgTypes.Media{
					Videos: []tgTypes.MediaObject{
						{
							Name:       "video",
							Url:        "https://v16-notes.tiktokcdn-us.com/hdplay.mp4",
							NeedUpload: true,
						},
					},
				},
			},
		},
	}
	if diff := deep.Equal(got, want); diff != nil {
		t.Errorf("Map() diff = %v", diff)
	}
}

func TestMapSlideshow(t *testing.T) {
	response := &Response{}
	if err := json.Unmarshal([]byte(slideshowResponse), response); err != nil {
		t.Fatal(err)
	}

	got, err := Map(response)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(got.Tweets) != 1 {
		t.Fatalf("unexpected tweets: %+v", got.Tweets)
	}

	photos := got.Tweets[0].Media.Photos
	if len(photos) != 2 {
		t.Fatalf("unexpected photos: %+v", photos)
	}
	if photos[0].Url != "https://p16-common-sign.tiktokcdn-us.com/1.jpeg" {
		t.Errorf("unexpected photo url: %s", photos[0].Url)
	}
	if len(got.Tweets[0].Media.Videos) != 0 {
		t.Errorf("slideshow must not contain videos")
	}
}

func TestMapTooBigVideo(t *testing.T) {
	response := &Response{}
	if err := json.Unmarshal([]byte(videoResponse), response); err != nil {
		t.Fatal(err)
	}
	response.Data.HDSize = 500 * 1024 * 1024
	response.Data.Size = 500 * 1024 * 1024
	response.Data.WMSize = 500 * 1024 * 1024

	if _, err := Map(response); err == nil {
		t.Fatal("expected error, got nil")
	}
}

func TestMapEmptyData(t *testing.T) {
	if _, err := Map(&Response{Code: -1, Msg: "error"}); err == nil {
		t.Fatal("expected error, got nil")
	}
}

func TestService_GetTweetError(t *testing.T) {
	service := NewService(clientMock{err: errors.New("request failed")}, mapperMock{})

	if _, err := service.GetVideo(context.Background(), "https://vt.tiktok.com/xxx/"); err == nil {
		t.Fatal("expected error, got nil")
	}
}
