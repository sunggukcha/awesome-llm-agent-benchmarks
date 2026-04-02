package storage

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"awesome-llm-agent-benchmarks/internal/model"

	"gopkg.in/yaml.v3"
)

var nonAlphanumericRegex = regexp.MustCompile(`[^a-z0-9]+`)

func Slugify(s string) string {
	s = strings.ToLower(s)
	s = nonAlphanumericRegex.ReplaceAllString(s, "-")
	return strings.Trim(s, "-")
}

func SaveBenchmark(b model.Benchmark) error {
	if b.Name == "" {
		return fmt.Errorf("benchmark Name is required")
	}

	slug := Slugify(b.Name)
	if slug == "" {
		return fmt.Errorf("invalid benchmark name: cannot generate valid filename")
	}

	filename := filepath.Join("data", "benchmarks", slug+".yaml")
	
	// Create directory if not exists
	err := os.MkdirAll(filepath.Dir(filename), 0755)
	if err != nil {
		return err
	}

	// We wrap it in a slice since the TEMPLATE format is a YAML array.
	data := []model.Benchmark{b}
	
	yamlData, err := yaml.Marshal(&data)
	if err != nil {
		return err
	}

	return os.WriteFile(filename, yamlData, 0644)
}
