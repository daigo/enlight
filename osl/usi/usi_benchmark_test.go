package usi

import (
	"time"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	"github.com/onsi/gomega/gmeasure"
)

var _ = Describe("usi", func() {

	It("should build a NumEffectState from a USI line quickly", func() {
		experiment := gmeasure.NewExperiment("MakeState")
		AddReportEntry(experiment.Name, experiment)

		experiment.Sample(func(idx int) {
			sfen := "sfen ln1g1g3/1ksss2+R1/pppp3+B1/4Pp3/4p4/2PL5/PPnP1PP1P/4GK1S1/1+b1G3NL b RL3Pnp 1 moves 6i5i"
			experiment.MeasureDuration("runtime", func() {
				_, err := MakeState(sfen)
				Expect(err).ShouldNot(HaveOccurred())
			})
		}, gmeasure.SamplingConfig{N: 100})

		runtime := experiment.GetStats("runtime")
		Expect(runtime.DurationFor(gmeasure.StatMax)).
			Should(BeNumerically("<", 10*time.Millisecond),
				"MakeState() shouldn't take too long.")
	})
})

/* vim: set ts=4 sw=4 ft=go : */
