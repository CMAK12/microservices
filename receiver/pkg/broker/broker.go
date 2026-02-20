package broker

import "context"

type Broker interface {
	SendMessage(ctx context.Context, topic, message string) error
}
