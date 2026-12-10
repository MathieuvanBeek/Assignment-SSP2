package ports

import (
	"context"

	"southpark-messenger-api/domain"
)

type MessagePublisher interface {
	Publish(context.Context, domain.Message) error
	Close() error
}
