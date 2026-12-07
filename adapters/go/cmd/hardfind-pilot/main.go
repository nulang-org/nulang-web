package main

import (
	"github.com/nulang-org/nulang-web/adapters/go/benchmark"
	"github.com/nulang-org/nulang-web/adapters/go/examples/hardfind"
	"log"
	"net/http"
	"time"
)

func handler() http.Handler {
	return hardfind.New(benchmark.Fixtures())
}
func main() {
	s := &http.Server{Addr: "127.0.0.1:8097", Handler: handler(), ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 10 * time.Second, WriteTimeout: 10 * time.Second, IdleTimeout: 30 * time.Second}
	log.Fatal(s.ListenAndServe())
}
