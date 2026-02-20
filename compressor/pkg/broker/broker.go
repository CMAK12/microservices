package broker

import (
	"context"
)

type Broker interface {
	SendMessage(ctx context.Context, topic, message string) error
	Subscribe(ctx context.Context, handler func(context.Context, string) error) error
	PurgeQueue(ctx context.Context) error
}
