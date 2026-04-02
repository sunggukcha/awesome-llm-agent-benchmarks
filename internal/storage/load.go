package storage

import (
	"os"
	"path/filepath"

	"awesome-llm-agent-benchmarks/internal/model"
	"gopkg.in/yaml.v3"
)

func LoadAllBenchmarks() ([]model.Benchmark, error) {
	dir := filepath.Join("data", "benchmarks")
	files, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}

	var benchmarks []model.Benchmark

	for _, file := range files {
		if filepath.Ext(file.Name()) != ".yaml" || file.Name() == "TEMPLATE.yaml" {
			continue
		}

		path := filepath.Join(dir, file.Name())
		content, err := os.ReadFile(path)
		if err != nil {
			return nil, err
		}

		var slice []model.Benchmark
		if err := yaml.Unmarshal(content, &slice); err == nil && len(slice) > 0 {
			benchmarks = append(benchmarks, slice[0])
		} else {
			var b model.Benchmark
			if err := yaml.Unmarshal(content, &b); err == nil {
				benchmarks = append(benchmarks, b)
			}
		}
	}

	return benchmarks, nil
}
