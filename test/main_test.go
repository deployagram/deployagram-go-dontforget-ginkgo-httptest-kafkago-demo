package dontforget_test

import (
	"context"
	"fmt"
	"os"
	"testing"

	"github.com/deployagram/deployagram-go-dontforget-ginkgo-httptest-kafkago-demo/dontforget"
	"github.com/deployagram/deployagram-go-dontforget-ginkgo-httptest-kafkago-demo/internal/registry"
	kafkastack "github.com/deployagram/deployagram-go/kafka-stack"
	"github.com/onsi/ginkgo/v2"
)

// brokers and registryURL point at the Kafka stack that TestMain starts for the package.
var (
	brokers     []string
	registryURL string
)

// TestMain starts one Kafka broker and Schema Registry for the package, and stops them after the tests.
func TestMain(m *testing.M) {
	stack, err := kafkastack.Start(context.Background())
	if err != nil {
		fmt.Fprintln(os.Stderr, "could not start Kafka:", err)
		os.Exit(1)
	}
	brokers = []string{stack.Bootstrap}
	registryURL = stack.RegistryURL
	code := m.Run()
	stack.Stop()
	os.Exit(code)
}

func schemaRegistry() *registry.Client {
	return registry.New(registryURL)
}

// startApplication runs the consumer for topic, sending its emails to emailerURL, until the spec ends.
func startApplication(topic, emailerURL string) {
	app, err := dontforget.Start(context.Background(), dontforget.Config{
		Brokers:  brokers,
		Topic:    topic,
		Group:    consumerGroup,
		Registry: schemaRegistry(),
		Mailer:   dontforget.NewEmailerClient(emailerURL),
	})
	if err != nil {
		ginkgo.Fail(err.Error())
	}
	ginkgo.DeferCleanup(app.Stop)
}
