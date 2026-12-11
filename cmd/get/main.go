package main

import (
	"crypto/tls"
	"fmt"
	"io"
	"net/http"
	"os"
)

// Does an HTTP GET and prints the response message to stdout.
// Takes exactly 1 command line argument, the URL to GET.
func main() {
	tlsCfg := &tls.Config{}
	tr := &http.Transport{TLSClientConfig: tlsCfg}
	hc := &http.Client{Transport: tr}
	urlS := os.Args[1]
	resp, err := hc.Get(urlS)
	if err != nil {
		fmt.Fprintf(os.Stderr, "GET %q failed: %v", urlS, err)
		os.Exit(86)
	}
	fmt.Printf("%s %s\n", resp.Proto, resp.Status)
	for hKey, hVal := range resp.Header {
		fmt.Printf("%s: %s\n", hKey, hVal)
	}
	fmt.Println()
	io.Copy(os.Stdout, resp.Body)
}
