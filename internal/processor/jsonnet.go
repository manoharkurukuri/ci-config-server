package processor

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	jsonnet "github.com/google/go-jsonnet"
	"gopkg.in/yaml.v3"
)

// Only explicitly loaded top-level .libsonnet files may be imported.
// No filesystem importer is attached to the Jsonnet VM.
func loadLibraries(dir string) (map[string]string, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}
	libs := make(map[string]string)
	for _, entry := range entries {
		if !entry.Type().IsRegular() || !strings.HasSuffix(entry.Name(), ".libsonnet") {
			continue
		}
		data, err := os.ReadFile(filepath.Join(dir, entry.Name()))
		if err != nil {
			return nil, err
		}
		libs[entry.Name()] = string(data)
	}
	return libs, nil
}

func (p *Processor) evaluate(source string) (string, error) {
	vm := jsonnet.MakeVM()
	vm.MaxStack = 300
	imports := make(map[string]jsonnet.Contents, len(p.libraries))
	for name, data := range p.libraries {
		imports[name] = jsonnet.MakeContents(data)
	}
	vm.Importer(&jsonnet.MemoryImporter{Data: imports})
	output, err := vm.EvaluateAnonymousSnippet("pipeline.jsonnet", source)
	if err != nil {
		return "", fmt.Errorf("Jsonnet evaluation: %w", err)
	}
	var pipeline map[string]any
	if err := json.Unmarshal([]byte(output), &pipeline); err != nil {
		return "", err
	}
	if pipeline == nil {
		return "", fmt.Errorf("Jsonnet must produce a workflow object")
	}
	steps, ok := pipeline["steps"].([]any)
	if !ok || len(steps) == 0 {
		return "", fmt.Errorf("Jsonnet must produce a nonempty steps list")
	}
	for _, item := range steps {
		if _, ok := item.(map[string]any); !ok {
			return "", fmt.Errorf("each step must be an object")
		}
	}
	result, err := yaml.Marshal(pipeline)
	return string(result), err
}
