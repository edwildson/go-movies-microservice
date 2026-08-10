package mongodb_test

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

func TestSeedFileShape(t *testing.T) {
	t.Parallel()

	path := filepath.Join("..", "..", "..", "..", "..", "data", "movies.json")
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read movies.json: %v", err)
	}

	var movies []struct {
		ID    int64  `json:"id"`
		Title string `json:"title"`
		Year  string `json:"year"`
	}
	if err := json.Unmarshal(data, &movies); err != nil {
		t.Fatalf("unmarshal movies.json: %v", err)
	}
	if len(movies) == 0 {
		t.Fatal("movies.json is empty")
	}
	if movies[0].ID == 0 || movies[0].Title == "" || movies[0].Year == "" {
		t.Fatalf("unexpected first movie: %#v", movies[0])
	}
}
