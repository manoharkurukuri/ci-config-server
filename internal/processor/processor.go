package processor

import (
	"fmt"
	"strings"

	"github.com/manoharkurukuri/ci-config-server/internal/model"
)

// Processor is immutable after startup; each request gets its own maps/VM.
type Processor struct {
	libraries map[string]string
	defaults  map[string]any
}

func New(libraryDir, defaultsYAML string) (*Processor, error) {
	libs, err := loadLibraries(libraryDir)
	if err != nil {
		return nil, err
	}
	defaults, err := parseDefaults(defaultsYAML)
	if err != nil {
		return nil, fmt.Errorf("server defaults: %w", err)
	}
	return &Processor{libraries: libs, defaults: defaults}, nil
}

// Process returns the configs, a log-friendly processing mode, and an error.
func (p *Processor) Process(files []model.Config) ([]model.Config, string, error) {
	// Search every received file before considering YAML. First Jsonnet wins.
	for _, file := range files {
		if strings.HasSuffix(file.Name, ".jsonnet") {
			data, err := p.evaluate(file.Data)
			if err != nil {
				return nil, "jsonnet", err
			}
			return []model.Config{{Name: ".woodpecker.yaml", Data: data}}, "jsonnet", nil
		}
	}
	result := make([]model.Config, len(files))
	copy(result, files)
	changed := false
	for i, file := range result {
		if !isPipelineYAML(file.Name) {
			continue
		}
		data, modified, err := mergePipeline(file.Data, p.defaults)
		if err != nil {
			return nil, "yaml", fmt.Errorf("%s: %w", file.Name, err)
		}
		if modified {
			result[i].Data = data
			changed = true
		}
	}
	if changed {
		return result, "yaml-merged", nil
	}
	return result, "passthrough", nil
}

func isPipelineYAML(name string) bool {
	return name == ".woodpecker.yaml" || name == ".woodpecker.yml" ||
		(strings.HasPrefix(name, ".woodpecker/") && (strings.HasSuffix(name, ".yaml") || strings.HasSuffix(name, ".yml")))
}
