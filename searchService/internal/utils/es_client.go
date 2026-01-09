package utils

import (
	"fmt"
	"log"
	"os"

	"github.com/elastic/go-elasticsearch/v8"
)

// NewElasticsearchClient creates and returns a new Elasticsearch client.
// It reads connection details (URL, username, password) from environment variables:
//   - ELASTICSEARCH_URL
//   - ELASTICSEARCH_USERNAME
//   - ELASTICSEARCH_PASSWORD
//
// After creating the client, it performs a test request to verify the connection.
// Returns an error if the client could not be created or the connection test fails.
func NewElasticsearchClient() (*elasticsearch.Client, error) {
	cfg := elasticsearch.Config{
		Addresses: []string{os.Getenv("ELASTICSEARCH_URL")},
		Username:  os.Getenv("ELASTICSEARCH_USERNAME"),
		Password:  os.Getenv("ELASTICSEARCH_PASSWORD"),
	}

	client, err := elasticsearch.NewClient(cfg)
	if err != nil {
		return nil, err
	}

	// Test connection
	res, err := client.Info()
	if err != nil {
		return nil, err
	}
	defer res.Body.Close()

	if res.IsError() {
		return nil, fmt.Errorf("elasticsearch error: %s", res.String())
	}

	log.Println("Connected to Elasticsearch successfully")
	return client, nil
}
