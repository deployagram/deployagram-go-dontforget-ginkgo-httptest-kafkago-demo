package dontforget_test

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"time"

	"github.com/deployagram/deployagram-go-dontforget-ginkgo-httptest-kafkago-demo/dontforget"
	"github.com/onsi/ginkgo/v2"
	"github.com/onsi/gomega"
)

var _ = ginkgo.Describe("SuggestionProcessingTest", func() {
	var (
		emailer  *emailerDouble
		topic    string
		schemaID int
	)

	ginkgo.BeforeEach(func() {
		emailer = startEmailerDouble(ginkgo.GinkgoT())
		topic = uniqueTopic(ginkgo.GinkgoT())
		schemaID = registerSchema(ginkgo.GinkgoT(), topic)
		startApplication(topic, emailer.URL())
	})

	ginkgo.It("messageIsProcessed", func() {
		whenMessageArrivesOnKafka(topic, schemaID)

		thenEmailerIsCalledWithTheSuggestion(emailer)
	})
})

var _ = ginkgo.Describe("Suggestion email", func() {
	ginkgo.It("usesOnlyTheSurnamesOfTheAuthors", func() {
		suggestion := givenSuggestion()

		email := whenEmailIsBuilt(suggestion)

		thenTheEmailIs(email, expectedEmail)
	})
})

func uniqueTopic(t ginkgoTB) string {
	raw := make([]byte, 4)
	if _, err := rand.Read(raw); err != nil {
		t.Fatal(err)
	}
	topic := topicBase + "-" + hex.EncodeToString(raw)
	createTopic(t, brokers, topic)
	return topic
}

func registerSchema(t ginkgoTB, topic string) int {
	schema := readSchema(t)
	id, err := schemaRegistry().Register(context.Background(), topic+"-value", schema)
	if err != nil {
		t.Fatal(err)
	}
	return id
}

func whenMessageArrivesOnKafka(topic string, schemaID int) {
	value, err := schemaRegistry().Encode(context.Background(), schemaID, sampleSuggestion)
	gomega.Expect(err).NotTo(gomega.HaveOccurred())
	produce(topic, value)
}

func thenEmailerIsCalledWithTheSuggestion(emailer *emailerDouble) {
	gomega.Eventually(emailer.Received, 20*time.Second, 100*time.Millisecond).Should(gomega.ContainElement(expectedEmail))
}

func givenSuggestion() dontforget.SuggestionMessage {
	return sampleSuggestion
}

func whenEmailIsBuilt(message dontforget.SuggestionMessage) dontforget.EmailRequest {
	return dontforget.EmailFor(message)
}

func thenTheEmailIs(actual, expected dontforget.EmailRequest) {
	gomega.Expect(actual).To(gomega.Equal(expected))
}
