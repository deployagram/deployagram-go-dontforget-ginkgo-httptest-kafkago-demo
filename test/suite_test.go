package dontforget_test

import (
	"testing"

	"github.com/onsi/ginkgo/v2"
	"github.com/onsi/gomega"
)

// TestSuggestionProcessing runs the Ginkgo specs in this package.
func TestSuggestionProcessing(t *testing.T) {
	gomega.RegisterFailHandler(ginkgo.Fail)
	ginkgo.RunSpecs(t, "Don't Forget")
}
