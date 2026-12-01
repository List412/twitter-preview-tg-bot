package fxtwitter

import (
	"fmt"
	"net/url"
	"sort"
	"strconv"
	"time"

	"github.com/pkg/errors"

	"github.com/list412/twitter-preview-tg-bot/internal/events/telegram/tgTypes"
)

// maxVideoSize is the Telegram Bot API upload limit for bots
const maxVideoSize = 50 * 1024 * 1024

type Downloader interface {
	FileSize(url string) (uint64, error)
}

type Mapper struct {
	Downloader Downloader
}

func (m Mapper) Map(response *Response) (tgTypes.TweetThread, error) {
	if response == nil || response.Status == nil {
		message := "empty response"
		if response != nil && response.Message != "" {
			message = response.Message
		}
		return tgTypes.TweetThread{}, errors.New(message)
	}

	parsedTweet := response.Status

	tweet := tgTypes.TweetThread{
		UserName: parsedTweet.Author.Name,
		UserId:   parsedTweet.Author.ScreenName,
		Likes:    parsedTweet.Likes,
		Retweets: parsedTweet.Reposts,
		Quotes:   parsedTweet.Quotes,
		Replies:  parsedTweet.Replies,
	}

	if parsedTweet.Views != nil {
		tweet.Views = strconv.FormatInt(*parsedTweet.Views, 10)
	}

	tweetTime, err := time.Parse("Mon Jan 02 15:04:05 -0700 2006", parsedTweet.CreatedAt)
	if err != nil {
		tweetTime = time.Now()
	}
	tweet.Time = tweetTime

	if parsedTweet.CommunityNote != nil && parsedTweet.CommunityNote.Text != "" {
		tweet.UserNote = tgTypes.UserNote{
			Title: "Community Note",
			Text:  parsedTweet.CommunityNote.Text,
		}
	}

	tweetContent := tgTypes.TweetContent{Text: parsedTweet.Text}

	for _, photo := range parsedTweet.Media.Photos {
		if photo.Type == "gif" {
			tweetContent.Media.Videos = append(tweetContent.Media.Videos, tgTypes.MediaObject{
				Name:       photo.ID,
				Url:        photo.URL,
				NeedUpload: true,
			})
			continue
		}

		tweetContent.Media.Photos = append(tweetContent.Media.Photos, tgTypes.MediaObject{
			Name: photo.ID,
			Url:  photoURL(photo.URL),
		})
	}

	for i, video := range parsedTweet.Media.Videos {
		videoURL, err := m.pickVideoURL(video)
		if err != nil {
			return tgTypes.TweetThread{}, errors.Wrap(err, "error getting video variant")
		}

		tweetContent.Media.Videos = append(tweetContent.Media.Videos, tgTypes.MediaObject{
			Name:       videoName(video, i),
			Url:        videoURL,
			NeedUpload: true,
		})
	}

	tweet.Tweets = append(tweet.Tweets, tweetContent)

	return tweet, nil
}

// photoURL returns a photo URL of a size Telegram can accept as a photo:
// fxtwitter reports original images, which can be bigger than the 10 MB limit
func photoURL(rawURL string) string {
	u, err := url.Parse(rawURL)
	if err != nil || u.Host != "pbs.twimg.com" {
		return rawURL
	}

	query := u.Query()
	query.Set("name", "large")
	u.RawQuery = query.Encode()

	return u.String()
}

func videoName(video Video, index int) string {
	if video.ID != "" {
		return video.ID
	}
	return fmt.Sprintf("video_%d", index)
}

// pickVideoURL returns the best mp4 variant which fits Telegram upload limit
func (m Mapper) pickVideoURL(video Video) (string, error) {
	formats := make([]Format, 0, len(video.Formats))
	for _, format := range video.Formats {
		if format.Container != "mp4" || format.URL == "" {
			continue
		}
		formats = append(formats, format)
	}

	sort.Slice(formats, func(i, j int) bool {
		return formats[i].Bitrate > formats[j].Bitrate
	})

	if m.Downloader != nil {
		for _, format := range formats {
			size, err := m.Downloader.FileSize(format.URL)
			if err != nil {
				continue
			}
			if size <= maxVideoSize {
				return format.URL, nil
			}
		}
	}

	// fall back to the smallest variant, so there is a chance to fit the limit
	if len(formats) > 0 {
		return formats[len(formats)-1].URL, nil
	}
	if video.URL != "" {
		return video.URL, nil
	}

	return "", errors.New("video has no mp4 url")
}
