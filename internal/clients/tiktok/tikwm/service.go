package tikwm

import (
	"context"

	"github.com/pkg/errors"

	"github.com/list412/twitter-preview-tg-bot/internal/events/telegram/tgTypes"
)

func NewService(client ClientI, mapper MapperI) *Service {
	return &Service{client: client, mapper: mapper}
}

type Service struct {
	client ClientI
	mapper MapperI
}

type MapperI interface {
	Map(response *Response) (tgTypes.TweetThread, error)
}

type ClientI interface {
	GetVideo(ctx context.Context, link string) (*Response, error)
}

func (s Service) GetVideo(ctx context.Context, id string) (tgTypes.TweetThread, error) {
	response, err := s.client.GetVideo(ctx, id)
	if err != nil {
		return tgTypes.TweetThread{}, errors.Wrap(err, "get video")
	}

	video, err := s.mapper.Map(response)
	if err != nil {
		return tgTypes.TweetThread{}, errors.Wrap(err, "map")
	}

	return video, nil
}
