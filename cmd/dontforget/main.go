// Command dontforget reads suggestions from Kafka and emails each one to the Emailer.
//
// Settings come from the environment:
//
//	KAFKA_BROKERS        comma-separated brokers (default localhost:9092)
//	SCHEMA_REGISTRY_URL  the Confluent Schema Registry (default http://localhost:8081)
//	EMAILER_BASE_URL     the Emailer (default http://localhost:9001)
package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"strings"
	"syscall"

	"github.com/deployagram/deployagram-go-dontforget-ginkgo-httptest-kafkago-demo/dontforget"
	"github.com/deployagram/deployagram-go-dontforget-ginkgo-httptest-kafkago-demo/internal/registry"
)

// topic is Deployagram's qualified name for the cross-org topic. "__COLON__" stands in for ":",
// which a Kafka topic name cannot contain.
const topic = "ORG_ctm_01m1j08sx96792d2tysabvyadp__COLON__SuppliedSuggestionsTopic"

func main() {
	brokers := strings.Split(env("KAFKA_BROKERS", "localhost:9092"), ",")
	app, err := dontforget.Start(context.Background(), dontforget.Config{
		Brokers:  brokers,
		Topic:    topic,
		Group:    "boot-dont-forget",
		Registry: registry.New(env("SCHEMA_REGISTRY_URL", "http://localhost:8081")),
		Mailer:   dontforget.NewEmailerClient(env("EMAILER_BASE_URL", "http://localhost:9001")),
	})
	if err != nil {
		log.Fatal(err)
	}
	log.Printf("Reading %s with the Emailer at %s", strings.Join(brokers, ","), env("EMAILER_BASE_URL", "http://localhost:9001"))

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGINT, syscall.SIGTERM)
	<-stop
	app.Stop()
}

func env(name, fallback string) string {
	if value := os.Getenv(name); value != "" {
		return value
	}
	return fallback
}
