package fxtwitter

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

func (c clientMock) GetTweet(ctx context.Context, id string) (*Response, error) {
	return c.response, c.err
}

type downloaderMock struct {
	size uint64
	err  error
}

func (d downloaderMock) FileSize(url string) (uint64, error) {
	return d.size, d.err
}

const photoTweetResponse = `{
	"code": 200,
	"message": "OK",
	"status": {
		"type": "status",
		"url": "https://x.com/ezlnvive/status/2127525884571574737",
		"id": "2127525884571574737",
		"text": "essa é possivelmente a imagem mais amaldiçoada que eu já vi na minha vida",
		"author": {
			"screen_name": "ezlnvive",
			"id": "2039318879831224321",
			"name": "Milkshakespeare"
		},
		"replies": 347,
		"reposts": 1745,
		"likes": 20066,
		"quotes": 550,
		"views": 356248,
		"created_at": "Mon Nov 30 22:11:13 +0000 2026",
		"community_note": null,
		"media": {
			"all": [
				{
					"type": "photo",
					"id": "2127525877965582336",
					"url": "https://pbs.twimg.com/media/HYZ9g46W8AAJvwh.jpg?name=orig",
					"width": 1170,
					"height": 1504
				}
			],
			"photos": [
				{
					"type": "photo",
					"id": "2127525877965582336",
					"url": "https://pbs.twimg.com/media/HYZ9g46W8AAJvwh.jpg?name=orig",
					"width": 1170,
					"height": 1504
				}
			]
		}
	},
	"author": {
		"screen_name": "ezlnvive",
		"id": "2039318879831224321",
		"name": "Milkshakespeare"
	}
}`

const videoTweetResponse = `{
	"code": 200,
	"message": "OK",
	"status": {
		"type": "status",
		"url": "https://x.com/emotional_pink/status/2127714944259125757",
		"id": "2127714944259125757",
		"text": "かわいい女の子でいてくれてありがとう",
		"author": {
			"screen_name": "emotional_pink",
			"id": "1254155752882630656",
			"name": "きよ"
		},
		"replies": 0,
		"reposts": 5,
		"likes": 62,
		"quotes": 0,
		"views": 1051,
		"created_at": "Tue Dec 01 10:42:28 +0000 2026",
		"media": {
			"all": [
				{
					"id": "2127714914081165312",
					"url": "https://video.twimg.com/amplify_video/2127714914081165312/vid/avc1/1264x720/fTdRAClzJ_WxlQZE.mp4?tag=29",
					"duration": 13.71,
					"width": 1264,
					"height": 720,
					"format": "video/mp4",
					"type": "video",
					"formats": [
						{
							"url": "https://video.twimg.com/amplify_video/2127714914081165312/pl/RUpoteavWuDsrI3a.m3u8?tag=29",
							"container": "m3u8"
						},
						{
							"url": "https://video.twimg.com/amplify_video/2127714914081165312/vid/avc1/474x270/ek1X4wQLH5J9GUEn.mp4?tag=29",
							"bitrate": 256000,
							"container": "mp4",
							"codec": "h264"
						},
						{
							"url": "https://video.twimg.com/amplify_video/2127714914081165312/vid/avc1/632x360/nLZjn2pvIF9p9Ie7.mp4?tag=29",
							"bitrate": 832000,
							"container": "mp4",
							"codec": "h264"
						},
						{
							"url": "https://video.twimg.com/amplify_video/2127714914081165312/vid/avc1/1264x720/fTdRAClzJ_WxlQZE.mp4?tag=29",
							"bitrate": 2176000,
							"container": "mp4",
							"codec": "h264"
						}
					]
				}
			],
			"videos": [
				{
					"id": "2127714914081165312",
					"url": "https://video.twimg.com/amplify_video/2127714914081165312/vid/avc1/1264x720/fTdRAClzJ_WxlQZE.mp4?tag=29",
					"duration": 13.71,
					"width": 1264,
					"height": 720,
					"format": "video/mp4",
					"type": "video",
					"formats": [
						{
							"url": "https://video.twimg.com/amplify_video/2127714914081165312/pl/RUpoteavWuDsrI3a.m3u8?tag=29",
							"container": "m3u8"
						},
						{
							"url": "https://video.twimg.com/amplify_video/2127714914081165312/vid/avc1/474x270/ek1X4wQLH5J9GUEn.mp4?tag=29",
							"bitrate": 256000,
							"container": "mp4",
							"codec": "h264"
						},
						{
							"url": "https://video.twimg.com/amplify_video/2127714914081165312/vid/avc1/632x360/nLZjn2pvIF9p9Ie7.mp4?tag=29",
							"bitrate": 832000,
							"container": "mp4",
							"codec": "h264"
						},
						{
							"url": "https://video.twimg.com/amplify_video/2127714914081165312/vid/avc1/1264x720/fTdRAClzJ_WxlQZE.mp4?tag=29",
							"bitrate": 2176000,
							"container": "mp4",
							"codec": "h264"
						}
					]
				}
			]
		}
	},
	"author": {
		"screen_name": "emotional_pink",
		"id": "1254155752882630656",
		"name": "きよ"
	}
}`

func TestMapper_MapPhotoTweet(t *testing.T) {
	response := &Response{}
	if err := json.Unmarshal([]byte(photoTweetResponse), response); err != nil {
		t.Fatal(err)
	}

	mapper := Mapper{Downloader: downloaderMock{size: 100}}

	got, err := mapper.Map(response)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	expectedTime, err := time.Parse("Mon Jan 02 15:04:05 -0700 2006", "Mon Nov 30 22:11:13 +0000 2026")
	if err != nil {
		t.Fatal(err)
	}

	want := tgTypes.TweetThread{
		UserName: "Milkshakespeare",
		UserId:   "ezlnvive",
		Time:     expectedTime,
		Likes:    20066,
		Retweets: 1745,
		Quotes:   550,
		Views:    "356248",
		Replies:  347,
		Tweets: []tgTypes.TweetContent{
			{
				Text: "essa é possivelmente a imagem mais amaldiçoada que eu já vi na minha vida",
				Media: tgTypes.Media{
					Photos: []tgTypes.MediaObject{
						{
							Name: "2127525877965582336",
							Url:  "https://pbs.twimg.com/media/HYZ9g46W8AAJvwh.jpg?name=large",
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

func TestMapper_MapVideoTweet(t *testing.T) {
	response := &Response{}
	if err := json.Unmarshal([]byte(videoTweetResponse), response); err != nil {
		t.Fatal(err)
	}

	mapper := Mapper{Downloader: downloaderMock{size: 10 * 1024 * 1024}}

	got, err := mapper.Map(response)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	expectedTime, err := time.Parse("Mon Jan 02 15:04:05 -0700 2006", "Tue Dec 01 10:42:28 +0000 2026")
	if err != nil {
		t.Fatal(err)
	}

	want := tgTypes.TweetThread{
		UserName: "きよ",
		UserId:   "emotional_pink",
		Time:     expectedTime,
		Likes:    62,
		Retweets: 5,
		Quotes:   0,
		Views:    "1051",
		Replies:  0,
		Tweets: []tgTypes.TweetContent{
			{
				Text: "かわいい女の子でいてくれてありがとう",
				Media: tgTypes.Media{
					Videos: []tgTypes.MediaObject{
						{
							Name:       "2127714914081165312",
							Url:        "https://video.twimg.com/amplify_video/2127714914081165312/vid/avc1/1264x720/fTdRAClzJ_WxlQZE.mp4?tag=29",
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

func TestMapper_PickSmallestVideoWhenTooBig(t *testing.T) {
	response := &Response{}
	if err := json.Unmarshal([]byte(videoTweetResponse), response); err != nil {
		t.Fatal(err)
	}

	mapper := Mapper{Downloader: downloaderMock{size: 500 * 1024 * 1024}}

	got, err := mapper.Map(response)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	wantURL := "https://video.twimg.com/amplify_video/2127714914081165312/vid/avc1/474x270/ek1X4wQLH5J9GUEn.mp4?tag=29"
	if len(got.Tweets) != 1 || len(got.Tweets[0].Media.Videos) != 1 {
		t.Fatalf("unexpected media: %+v", got.Tweets)
	}
	if got.Tweets[0].Media.Videos[0].Url != wantURL {
		t.Errorf("Map() video url = %s, want %s", got.Tweets[0].Media.Videos[0].Url, wantURL)
	}
}

func TestService_GetTweetError(t *testing.T) {
	service := NewService(clientMock{err: errors.New("request failed")}, Mapper{})

	if _, err := service.GetTweet(context.Background(), "1"); err == nil {
		t.Fatal("expected error, got nil")
	}
}

func TestMapper_EmptyStatus(t *testing.T) {
	mapper := Mapper{}

	if _, err := mapper.Map(&Response{Code: 404, Message: "NOT_FOUND"}); err == nil {
		t.Fatal("expected error, got nil")
	}
}
