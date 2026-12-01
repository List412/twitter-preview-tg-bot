package tikwm

import (
	"fmt"
	"strconv"
	"time"

	"github.com/pkg/errors"

	"github.com/list412/twitter-preview-tg-bot/internal/events/telegram/tgTypes"
)

// maxVideoSize is the Telegram Bot API upload limit for bots
const maxVideoSize = 50 * 1024 * 1024

type Mapper struct{}

func (Mapper) Map(response *Response) (tgTypes.TweetThread, error) {
	return Map(response)
}

func Map(response *Response) (tgTypes.TweetThread, error) {
	if response == nil || response.Data == nil {
		return tgTypes.TweetThread{}, errors.New("empty response")
	}

	video := response.Data

	tweet := tgTypes.TweetThread{
		UserName: video.Author.Nickname,
		UserId:   video.Author.UniqueID,
		Time:     time.Unix(video.CreateTime, 0),
		Likes:    video.DiggCount,
		Views:    strconv.Itoa(video.PlayCount),
		Replies:  video.CommentCount,
		Retweets: video.ShareCount,
	}
	if tweet.UserId == "" {
		tweet.UserId = video.Author.ID
	}

	content := tgTypes.TweetContent{Text: video.Title}

	// photo slideshow posts have no video, only images
	if len(video.Images) > 0 {
		for i, image := range video.Images {
			content.Media.Photos = append(content.Media.Photos, tgTypes.MediaObject{
				Name: fmt.Sprintf("photo_%d", i),
				Url:  image,
			})
		}
	} else {
		videoURL, err := pickVideoURL(video)
		if err != nil {
			return tgTypes.TweetThread{}, errors.Wrap(err, "error getting video url")
		}

		content.Media.Videos = append(content.Media.Videos, tgTypes.MediaObject{
			Name:       "video",
			Url:        videoURL,
			NeedUpload: true,
		})
	}

	tweet.Tweets = append(tweet.Tweets, content)

	return tweet, nil
}

// pickVideoURL prefers a version without a watermark which fits Telegram upload limit
func pickVideoURL(video *Video) (string, error) {
	candidates := []struct {
		url  string
		size int64
	}{
		{video.HDPlay, video.HDSize},
		{video.Play, video.Size},
		{video.WMPlay, video.WMSize},
	}

	for _, candidate := range candidates {
		if candidate.url == "" {
			continue
		}
		if candidate.size == 0 || candidate.size <= maxVideoSize {
			return candidate.url, nil
		}
	}

	return "", errors.New("video is too big")
}
