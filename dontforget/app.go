package dontforget

import (
	"context"
	"fmt"
	"io"
	"log"

	"github.com/deployagram/deployagram-go-dontforget-ginkgo-httptest-kafkago-demo/internal/registry"
	"github.com/segmentio/kafka-go"
)

// MessageReader reads Kafka messages. A *kafka.Reader satisfies it.
type MessageReader interface {
	ReadMessage(ctx context.Context) (kafka.Message, error)
	io.Closer
}

// Config says where the application reads from and where it sends emails.
type Config struct {
	Brokers  []string
	Topic    string
	Group    string
	Registry *registry.Client
	Mailer   EmailSender
	// WrapReader, when set, wraps the reader. A test uses it to add Deployagram's reader.
	WrapReader func(*kafka.Reader) MessageReader
}

// App is a running consumer.
type App struct {
	reader MessageReader
	cancel context.CancelFunc
	done   chan struct{}
}

// Start joins the consumer group and reads the topic from its first message, so no message is missed.
func Start(ctx context.Context, cfg Config) (*App, error) {
	if len(cfg.Brokers) == 0 || cfg.Topic == "" {
		return nil, fmt.Errorf("a broker and a topic are required")
	}
	raw := kafka.NewReader(kafka.ReaderConfig{
		Brokers:     cfg.Brokers,
		GroupID:     cfg.Group,
		Topic:       cfg.Topic,
		StartOffset: kafka.FirstOffset,
	})
	var reader MessageReader = raw
	if cfg.WrapReader != nil {
		reader = cfg.WrapReader(raw)
	}
	loopCtx, cancel := context.WithCancel(ctx)
	app := &App{reader: reader, cancel: cancel, done: make(chan struct{})}
	go app.run(loopCtx, cfg)
	return app, nil
}

// Stop ends the loop and closes the reader, which leaves the group.
func (a *App) Stop() {
	a.cancel()
	_ = a.reader.Close()
	<-a.done
}

func (a *App) run(ctx context.Context, cfg Config) {
	defer close(a.done)
	for {
		message, err := a.reader.ReadMessage(ctx)
		if ctx.Err() != nil {
			return
		}
		if err != nil {
			log.Printf("dontforget: read failed: %v", err)
			continue
		}
		if err := handle(ctx, cfg, message); err != nil {
			log.Printf("dontforget: could not process the message at offset %d: %v", message.Offset, err)
		}
	}
}

// handle decodes one message and emails the suggestion.
func handle(ctx context.Context, cfg Config, message kafka.Message) error {
	if message.Value == nil {
		return nil
	}
	var suggestion SuggestionMessage
	if err := cfg.Registry.Decode(ctx, message.Value, &suggestion); err != nil {
		return fmt.Errorf("decode: %w", err)
	}
	return cfg.Mailer.SendEmail(ctx, EmailFor(suggestion))
}
