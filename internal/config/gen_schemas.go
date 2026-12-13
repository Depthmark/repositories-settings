//go:build ignore

// gen_schemas writes the JSON Schema of every settings file to
// docs/static/schemas/v1/, and removes a schema no file has any more.
// `go generate ./internal/config/...` runs it from this directory;
// TestSchemas_MatchTheCommittedFiles fails until its output is committed.
package main

import (
	"log"
	"os"
	"path/filepath"

	"github.com/Depthmark/repositories-settings/internal/config"
)

const dir = "../../docs/static/schemas/v1"

func main() {
	schemas, err := config.Schemas()
	if err != nil {
		log.Fatal(err)
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		log.Fatal(err)
	}
	stale, err := filepath.Glob(filepath.Join(dir, "*.json"))
	if err != nil {
		log.Fatal(err)
	}
	for _, path := range stale {
		if _, ok := schemas[filepath.Base(path)]; !ok {
			if err := os.Remove(path); err != nil {
				log.Fatal(err)
			}
		}
	}
	for name, b := range schemas {
		if err := os.WriteFile(filepath.Join(dir, name), b, 0o644); err != nil {
			log.Fatal(err)
		}
	}
}
