package dontforget_test

import (
	"context"
	"github.com/deployagram/deployagram-go-dontforget-ginkgo-httptest-kafkago-demo/dontforget"
	kafkagoinst "github.com/deployagram/deployagram-go/kafka-kafkago"
	"github.com/onsi/ginkgo/v2"
	"github.com/segmentio/kafka-go"
	"os"
	"testing"

	"github.com/deployagram/deployagram-go-dontforget-ginkgo-httptest-kafkago-demo/internal/registry"
	"github.com/deployagram/deployagram-go/gotest"
	kafkastack "github.com/deployagram/deployagram-go/kafka-stack"
)

// TestMain starts the Collector, then the Kafka broker and Schema Registry, and points the Collector at them.
func TestMain(m *testing.M) {
	os.Exit(gotest.MainWith(m, kafkastack.EnvironmentOptions(), kafkastack.BeforeRun))
}

// kafkaBrokers returns the broker that BeforeRun started for the run.
func kafkaBrokers() []string {
	return []string{kafkastack.Current().Bootstrap}
}

func schemaRegistry() *registry.Client {
	return registry.New(kafkastack.Current().RegistryURL)
}

// startApplication runs the consumer for topic, sending its emails to emailerURL, until the spec ends. The
// reader is wrapped so each message is reported to the Collector before the handler runs.
func startApplication(topic, emailerURL string) {
	logger := gotest.Environment().Logger
	app, err := dontforget.Start(context.Background(), dontforget.Config{
		Brokers:  kafkaBrokers(),
		Topic:    topic,
		Group:    consumerGroup,
		Registry: schemaRegistry(),
		Mailer:   dontforget.NewEmailerClient(emailerURL),
		WrapReader: func(reader *kafka.Reader) dontforget.MessageReader {
			return kafkagoinst.NewReader(reader, logger, "DontForget")
		},
	})
	if err != nil {
		ginkgo.Fail(err.Error())
	}
	ginkgo.DeferCleanup(app.Stop)
}
