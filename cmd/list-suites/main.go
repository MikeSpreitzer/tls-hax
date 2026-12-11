package main

import (
	"crypto/tls"
	"fmt"
	"strconv"
)

// This program prints the TLS "cipher suites" available,
// according to the stdlib package `crypto/tls`.
// This does not seem (yet) to fully comprehend TLS 1.3,
// which has factored out the concept of the "group"
// used in key agreement.
// Suite IDs and protocol versions are printed in hex.
func main() {
	goodSuites := tls.CipherSuites()
	insecureSuites := tls.InsecureCipherSuites()
	for _, suite := range append(goodSuites, insecureSuites...) {
		fmt.Printf("%4x %s %s %v\n", suite.ID, suite.Name, sliceMap(suite.SupportedVersions, fmtVersion), suite.Insecure)
	}
}

func sliceMap[Dom, Rng any](sl []Dom, mapFn func(Dom) Rng) []Rng {
	ans := make([]Rng, len(sl))
	for idx, dom := range sl {
		ans[idx] = mapFn(dom)
	}
	return ans
}

func fmtVersion(ver uint16) string {
	return strconv.FormatUint(uint64(ver), 16)
}
