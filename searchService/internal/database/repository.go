package database

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"strings"
	"time"

	"searchService/internal/models"

	"github.com/elastic/go-elasticsearch/v8"
	"github.com/elastic/go-elasticsearch/v8/esapi"
	"github.com/google/uuid"
)

// SearchRepository manages Elasticsearch operations for file documents.
type SearchRepository struct {
	es *elasticsearch.Client
}

// NewSearchRepository initializes the repository and ensures the index exists.
func NewSearchRepository(es *elasticsearch.Client) *SearchRepository {
	repo := &SearchRepository{es: es}
	if err := repo.createIndexMapping(); err != nil {
		log.Printf("Warning: Failed to create index mapping: %v", err)
	}
	return repo
}

// IndexFile indexes a single file document in Elasticsearch.
func (r *SearchRepository) IndexFile(file models.FileDocument) error {
	data, err := json.Marshal(file)
	if err != nil {
		return err
	}

	req := esapi.IndexRequest{
		Index:      "files",
		DocumentID: file.ID.String(),
		Body:       strings.NewReader(string(data)),
		Refresh:    "true",
	}

	res, err := req.Do(context.Background(), r.es)
	if err != nil {
		return err
	}
	defer res.Body.Close()

	if res.IsError() {
		return fmt.Errorf("elasticsearch error: %s", res.String())
	}
	return nil
}

// SearchFiles performs a search query with pagination for a given user.
func (r *SearchRepository) SearchFiles(req models.SearchRequest, userID uuid.UUID) (*models.SearchResponse, error) {
	query := r.buildSearchQuery(req, userID)

	var buf strings.Builder
	if err := json.NewEncoder(&buf).Encode(query); err != nil {
		return nil, err
	}

	searchReq := esapi.SearchRequest{
		Index: []string{"files"},
		Body:  strings.NewReader(buf.String()),
		From:  func() *int { v := (req.Page - 1) * req.PageSize; return &v }(),
		Size:  func() *int { v := req.PageSize; return &v }(),
	}

	res, err := searchReq.Do(context.Background(), r.es)
	if err != nil {
		return nil, err
	}
	defer res.Body.Close()

	if res.IsError() {
		return nil, fmt.Errorf("elasticsearch error: %s", res.String())
	}

	return r.parseSearchResponse(res, req.Page, req.PageSize)
}

// buildSearchQuery constructs the Elasticsearch query with filters and text search.
func (r *SearchRepository) buildSearchQuery(req models.SearchRequest, userID uuid.UUID) map[string]interface{} {
	mustClauses := []map[string]interface{}{}
	filterClauses := []map[string]interface{}{}

	// Text search
	if req.Query != "" {
		mustClauses = append(mustClauses, map[string]interface{}{
			"multi_match": map[string]interface{}{
				"query":     req.Query,
				"fields":    []string{"original_name^3", "filename^3", "tags^2", "content"},
				"type":      "best_fields",
				"fuzziness": "AUTO",
			},
		})
	}

	// Filters
	if req.MIMEType != "" {
		mustClauses = append(mustClauses, map[string]interface{}{
			"term": map[string]interface{}{"mime_type": req.MIMEType},
		})
	}
	if req.MinSize > 0 || req.MaxSize > 0 {
		sizeRange := map[string]interface{}{}
		if req.MinSize > 0 {
			sizeRange["gte"] = req.MinSize
		}
		if req.MaxSize > 0 {
			sizeRange["lte"] = req.MaxSize
		}
		mustClauses = append(mustClauses, map[string]interface{}{"range": map[string]interface{}{"size": sizeRange}})
	}
	if !req.StartDate.IsZero() || !req.EndDate.IsZero() {
		dateRange := map[string]interface{}{}
		if !req.StartDate.IsZero() {
			dateRange["gte"] = req.StartDate.Format(time.RFC3339)
		}
		if !req.EndDate.IsZero() {
			dateRange["lte"] = req.EndDate.Format(time.RFC3339)
		}
		mustClauses = append(mustClauses, map[string]interface{}{"range": map[string]interface{}{"uploaded_at": dateRange}})
	}
	if req.Uploader != "" {
		mustClauses = append(mustClauses, map[string]interface{}{
			"term": map[string]interface{}{"uploader_name": req.Uploader},
		})
	}

	// Security: user sees own files or public files
	filterClauses = append(filterClauses, map[string]interface{}{
		"bool": map[string]interface{}{
			"should": []map[string]interface{}{
				{"term": map[string]interface{}{"user_id": userID.String()}},
				{"term": map[string]interface{}{"is_public": true}},
			},
		},
	})

	return map[string]interface{}{
		"query": map[string]interface{}{
			"bool": map[string]interface{}{
				"must":   mustClauses,
				"filter": filterClauses,
			},
		},
	}
}

// parseSearchResponse parses the Elasticsearch search response into SearchResponse.
func (r *SearchRepository) parseSearchResponse(res *esapi.Response, page, pageSize int) (*models.SearchResponse, error) {
	var searchResult map[string]interface{}
	if err := json.NewDecoder(res.Body).Decode(&searchResult); err != nil {
		return nil, err
	}

	hits := searchResult["hits"].(map[string]interface{})
	total := int64(hits["total"].(map[string]interface{})["value"].(float64))
	hitsArray := hits["hits"].([]interface{})

	var results []models.FileDocument
	for _, hit := range hitsArray {
		source := hit.(map[string]interface{})["_source"].(map[string]interface{})
		var file models.FileDocument
		data, _ := json.Marshal(source)
		if err := json.Unmarshal(data, &file); err != nil {
			log.Printf("Error unmarshaling hit: %v", err)
			continue
		}
		results = append(results, file)
	}

	took := int64(searchResult["took"].(float64))
	return &models.SearchResponse{
		Results:    results,
		Total:      total,
		Page:       page,
		PageSize:   pageSize,
		TotalPages: int((total + int64(pageSize) - 1) / int64(pageSize)),
		Took:       took,
	}, nil
}

// GetFilterOptions returns available MIME types, uploaders, and size ranges for filtering.
func (r *SearchRepository) GetFilterOptions(userID uuid.UUID) (*models.FilterOptions, error) {
	query := map[string]interface{}{
		"size": 0,
		"query": map[string]interface{}{
			"bool": map[string]interface{}{
				"should": []map[string]interface{}{
					{"term": map[string]interface{}{"user_id": userID.String()}},
					{"term": map[string]interface{}{"is_public": true}},
				},
			},
		},
		"aggs": map[string]interface{}{
			"mime_types": map[string]interface{}{"terms": map[string]interface{}{"field": "mime_type", "size": 20}},
			"uploaders":  map[string]interface{}{"terms": map[string]interface{}{"field": "uploader_name", "size": 20}},
			"size_ranges": map[string]interface{}{
				"histogram": map[string]interface{}{"field": "size", "interval": 1048576},
			},
		},
	}

	var buf strings.Builder
	if err := json.NewEncoder(&buf).Encode(query); err != nil {
		return nil, err
	}

	res, err := esapi.SearchRequest{Index: []string{"files"}, Body: strings.NewReader(buf.String())}.Do(context.Background(), r.es)
	if err != nil {
		return nil, err
	}
	defer res.Body.Close()

	if res.IsError() {
		return nil, fmt.Errorf("elasticsearch error: %s", res.String())
	}

	return r.parseFilterAggregations(res)
}

// parseFilterAggregations extracts MIME types, uploaders, and size ranges from ES aggregations.
func (r *SearchRepository) parseFilterAggregations(res *esapi.Response) (*models.FilterOptions, error) {
	var searchResult map[string]interface{}
	if err := json.NewDecoder(res.Body).Decode(&searchResult); err != nil {
		return nil, err
	}

	aggs := searchResult["aggregations"].(map[string]interface{})

	var mimeTypes, uploaders, sizeRanges []string

	for _, bucket := range aggs["mime_types"].(map[string]interface{})["buckets"].([]interface{}) {
		mimeTypes = append(mimeTypes, bucket.(map[string]interface{})["key"].(string))
	}
	for _, bucket := range aggs["uploaders"].(map[string]interface{})["buckets"].([]interface{}) {
		uploaders = append(uploaders, bucket.(map[string]interface{})["key"].(string))
	}
	for _, bucket := range aggs["size_ranges"].(map[string]interface{})["buckets"].([]interface{}) {
		b := bucket.(map[string]interface{})
		if b["doc_count"].(float64) > 0 {
			sizeRanges = append(sizeRanges, fmt.Sprintf("%.0fMB+", b["key"].(float64)/1048576))
		}
	}

	return &models.FilterOptions{
		MIMETypes:  mimeTypes,
		Uploaders:  uploaders,
		SizeRanges: sizeRanges,
	}, nil
}

// DeleteFile removes a file document by ID from Elasticsearch.
func (r *SearchRepository) DeleteFile(fileID uuid.UUID) error {
	req := esapi.DeleteRequest{Index: "files", DocumentID: fileID.String()}
	res, err := req.Do(context.Background(), r.es)
	if err != nil {
		return err
	}
	defer res.Body.Close()

	if res.IsError() && res.StatusCode != 404 {
		return fmt.Errorf("elasticsearch error: %s", res.String())
	}
	return nil
}

// createIndexMapping ensures the "files" index exists with appropriate mapping and analyzers.
func (r *SearchRepository) createIndexMapping() error {
	mapping := `{
		"settings": {
			"number_of_shards": 1,
			"number_of_replicas": 0,
			"analysis": {
				"analyzer": {
					"autocomplete_analyzer": {
						"tokenizer": "autocomplete_tokenizer",
						"filter": ["lowercase"]
					}
				},
				"tokenizer": {
					"autocomplete_tokenizer": {
						"type": "edge_ngram",
						"min_gram": 1,
						"max_gram": 20,
						"token_chars": ["letter", "digit"]
					}
				}
			}
		},
		"mappings": {
			"properties": {
				"id": { "type": "keyword" },
				"user_id": { "type": "keyword" },
				"filename": { "type": "text", "analyzer": "autocomplete_analyzer", "search_analyzer": "standard", "fields": { "keyword": { "type": "keyword" } } },
				"original_name": { "type": "text", "analyzer": "autocomplete_analyzer", "search_analyzer": "standard", "fields": { "keyword": { "type": "keyword" } } },
				"mime_type": { "type": "keyword" },
				"size": { "type": "long" },
				"uploaded_at": { "type": "date" },
				"is_public": { "type": "boolean" },
				"uploader_name": { "type": "keyword" },
				"tags": { "type": "keyword" },
				"content": { "type": "text", "analyzer": "autocomplete_analyzer", "search_analyzer": "standard" }
			}
		}
	}`

	req := esapi.IndicesCreateRequest{Index: "files", Body: strings.NewReader(mapping)}
	res, err := req.Do(context.Background(), r.es)
	if err != nil {
		return err
	}
	defer res.Body.Close()

	if res.IsError() && res.StatusCode != 400 { // 400 means index exists
		return fmt.Errorf("elasticsearch error: %s", res.String())
	}
	return nil
}
