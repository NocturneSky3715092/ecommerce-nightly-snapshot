package main

import (
	"encoding/json"
	"fmt"
	"os"
	"time"

	"github.com/example/ecommerce-nightly-snapshot"
)

func main() {
	if len(os.Args) != 2 {
		fmt.Fprintln(os.Stderr, "usage: ecommerce_snapshot orders.json")
		os.Exit(2)
	}
	key := os.Getenv("INFRAI_API_KEY")
	client, err := snapshot.New(key)
	if err != nil {
		fail(err)
	}
	contents, err := os.ReadFile(os.Args[1])
	if err != nil {
		fail(err)
	}
	var orders []map[string]any
	if err := json.Unmarshal(contents, &orders); err != nil {
		fail(err)
	}
	bucket := envOr("ECOMMERCE_SNAPSHOT_BUCKET", "ecommerce-nightly-snapshots")
	objectKey := "orders/" + time.Now().UTC().Format("2006-01-02") + ".json"
	count, err := client.Store(bucket, objectKey, orders)
	if err != nil {
		fail(err)
	}
	fmt.Printf("stored %s; bucket now lists %d objects\n", objectKey, count)
}

func envOr(name, fallback string) string {
	if value := os.Getenv(name); value != "" {
		return value
	}
	return fallback
}

func fail(err error) {
	fmt.Fprintln(os.Stderr, err)
	os.Exit(1)
}
