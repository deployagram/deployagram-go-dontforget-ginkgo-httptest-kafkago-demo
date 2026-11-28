package dontforget_test

import (
	"context"
	"fmt"
	"time"

	"github.com/deployagram/deployagram-go-dontforget-ginkgo-httptest-kafkago-demo/dontforget"
	"github.com/deployagram/deployagram-go/core"
	deployagramginkgo "github.com/deployagram/deployagram-go/ginkgo"
	"github.com/deployagram/deployagram-go/gotest"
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
		startApplication(topic, gotest.Environment().ProxyURL)
	})

	// Installed after the BeforeEach above, so the double's port is known when the routing is posted.
	deployagramginkgo.Instrument(deployagramginkgo.Config{
		Name:        "SuggestionProcessingTest",
		ProxyConfig: func() map[string]string { return emailerRouting(emailer.Port()) },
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

// emailerRouting sends DontForget -> Emailer through the Proxy, which reaches the double on the host.
func emailerRouting(port int) map[string]string {
	// The Emailer belongs to another organisation, so its name is namespaced.
	return core.Route("DontForget", "ORG_ctm_01m2zttafctbr81r36aem7z8qw:Emailer", "Emailer/email",
		fmt.Sprintf("http://host.docker.internal:%d%s", port, dontforget.EmailPath))
}

func uniqueTopic(t ginkgoTB) string {
	topic := topicBase
	createTopic(t, kafkaBrokers(), topic)
	return topic
}

func registerSchema(t ginkgoTB, topic string) int {
	id, err := schemaRegistry().Register(context.Background(), topic+"-value", readSchema(t))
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
