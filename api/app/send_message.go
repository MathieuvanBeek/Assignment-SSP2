package app

import (
	"context"

	"southpark-messenger-api/domain"
	"southpark-messenger-api/ports"
)

type SendMessageService struct {
	publisher ports.MessagePublisher
}

func NewSendMessageService(publisher ports.MessagePublisher) SendMessageService {
	return SendMessageService{publisher: publisher}
}

func (s SendMessageService) Send(ctx context.Context, author, body string) (domain.Message, error) {
	message, err := domain.NewMessage(author, body)
	if err != nil {
		return domain.Message{}, err
	}
	if err := s.publisher.Publish(ctx, message); err != nil {
		return domain.Message{}, err
	}
	return message, nil
}
