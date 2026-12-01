// cpu-load-server is a small web server that does a fixed amount of CPU work
// for every request. It's built for Horizontal Pod Autoscaling demos, as a
// multi-architecture alternative to the php-apache example in the Kubernetes
// documentation, whose image (registry.k8s.io/hpa-example) is amd64 only.
package main

import (
	"fmt"
	"log"
	"math"
	"net/http"
	"os"
	"strconv"
)

func getenv(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}

func main() {
	port := getenv("PORT", "8080")

	// WORK is the number of loop iterations each request performs.
	work, err := strconv.Atoi(getenv("WORK", "7500000"))
	if err != nil || work < 0 {
		log.Fatalf("WORK must be a whole number of loop iterations, got %q", os.Getenv("WORK"))
	}

	host, _ := os.Hostname()

	mux := http.NewServeMux()

	mux.HandleFunc("/healthz", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintln(w, "ok")
	})

	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		x := 0.0001
		for i := 0; i < work; i++ {
			x += math.Sqrt(x)
		}
		// Using the result stops the compiler from removing the loop.
		w.Header().Set("X-Work-Result", strconv.FormatFloat(x, 'e', 3, 64))
		fmt.Fprintf(w, "OK! Served by %s\n", host)
	})

	log.Printf("cpu-load-server listening on :%s, doing %d iterations of work per request", port, work)
	log.Fatal(http.ListenAndServe(":"+port, mux))
}
