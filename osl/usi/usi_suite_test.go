package usi

import (
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"testing"
)

func TestEnlight(t *testing.T) {
	RegisterFailHandler(Fail)
	RunSpecs(t, "USI Suite")
}
