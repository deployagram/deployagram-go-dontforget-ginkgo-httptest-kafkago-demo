package dontforget_test

import (
	"os"

	"github.com/deployagram/deployagram-go-dontforget-ginkgo-httptest-kafkago-demo/dontforget"
)

// topicBase is Deployagram's qualified name for the cross-org topic. "__COLON__" stands in for ":".
const topicBase = "ORG_ctm_01m1j08sx96792d2tysabvyadp__COLON__SuppliedSuggestionsTopic"

const consumerGroup = "boot-dont-forget"

var sampleSuggestion = dontforget.SuggestionMessage{
	Email: "vitest@nodejs.com",
	Suggestion: dontforget.BookSuggestion{
		Name:    "Refactoring",
		Edition: "1st",
		Format:  "paperback",
		Authors: []string{"Fowler Martin", "Beck Kent"},
	},
}

var expectedEmail = dontforget.EmailRequest{
	Email:   "vitest@nodejs.com",
	Subject: "Don't forget to check this out!",
	Body:    "We think you've recently considered Refactoring (Fowler, Beck). The 1st edition is available in paperback!",
}

// ginkgoTB is the part of testing.TB the helpers use. Ginkgo's GinkgoT provides it.
type ginkgoTB interface {
	Fatal(args ...any)
	Helper()
}

func readSchema(t ginkgoTB) string {
	data, err := os.ReadFile("resources/dont_forget_message.avsc")
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

