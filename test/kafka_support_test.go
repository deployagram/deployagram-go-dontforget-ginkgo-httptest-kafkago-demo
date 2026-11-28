package dontforget_test

import (
	"context"
	"time"

	"github.com/onsi/gomega"
	"github.com/segmentio/kafka-go"
)

// createTopic creates a topic with one partition, so each spec has a topic of its own.
func createTopic(t ginkgoTB, brokers []string, topic string) {
	t.Helper()
	conn, err := kafka.Dial("tcp", kafkaBrokers()[0])
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	if err := conn.CreateTopics(kafka.TopicConfig{Topic: topic, NumPartitions: 1, ReplicationFactor: 1}); err != nil {
		t.Fatal(err)
	}
}

// produce writes one message, with value as its bytes, and waits for the broker to acknowledge it.
func produce(topic string, value []byte) {
	writer := &kafka.Writer{Addr: kafka.TCP(kafkaBrokers()...), Topic: topic, RequiredAcks: kafka.RequireAll}
	defer writer.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	gomega.Expect(writer.WriteMessages(ctx, kafka.Message{Value: value})).To(gomega.Succeed())
}
