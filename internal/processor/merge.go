package processor

import (
	"fmt"
	"io"
	"strings"

	"gopkg.in/yaml.v3"
)

func parseMap(data string) (map[string]any, error) {
	decoder := yaml.NewDecoder(strings.NewReader(data))
	var m map[string]any
	if err := decoder.Decode(&m); err != nil {
		return nil, err
	}
	if m == nil {
		return nil, fmt.Errorf("expected a YAML mapping")
	}
	var extra any
	if err := decoder.Decode(&extra); err != io.EOF {
		return nil, fmt.Errorf("expected one YAML document")
	}
	return m, nil
}

func parseDefaults(data string) (map[string]any, error) {
	if strings.TrimSpace(data) == "" {
		return map[string]any{}, nil
	}
	return parseMap(data)
}

// clone prevents merging from changing the global defaults shared by requests.
func clone(value any) any {
	switch v := value.(type) {
	case map[string]any:
		out := make(map[string]any, len(v))
		for k, item := range v {
			out[k] = clone(item)
		}
		return out
	case []any:
		out := make([]any, len(v))
		for i, item := range v {
			out[i] = clone(item)
		}
		return out
	default:
		return value
	}
}

// fillMissing keeps existing scalars, lists and nulls. Only maps recurse.
func fillMissing(target, defaults map[string]any) bool {
	changed := false
	for key, value := range defaults {
		existing, found := target[key]
		if !found {
			target[key] = clone(value)
			changed = true
			continue
		}
		a, aOK := existing.(map[string]any)
		b, bOK := value.(map[string]any)
		if aOK && bOK && fillMissing(a, b) {
			changed = true
		}
	}
	return changed
}

func mergePipeline(data string, defaults map[string]any) (string, bool, error) {
	pipeline, err := parseMap(data)
	if err != nil {
		return "", false, err
	}
	effective := map[string]any{}
	changed := false
	if raw, exists := pipeline["x-step-defaults"]; exists {
		override, ok := raw.(map[string]any)
		if !ok {
			return "", false, fmt.Errorf("x-step-defaults must be a mapping")
		}
		effective = clone(override).(map[string]any)
		delete(pipeline, "x-step-defaults")
		changed = true
	}
	fillMissing(effective, defaults)
	steps, ok := pipeline["steps"].([]any)
	if !ok {
		return "", false, fmt.Errorf("steps must be a list")
	}
	for _, raw := range steps {
		step, ok := raw.(map[string]any)
		if !ok {
			return "", false, fmt.Errorf("each step must be a mapping")
		}
		if fillMissing(step, effective) {
			changed = true
		}
	}
	if !changed {
		return data, false, nil
	}
	output, err := yaml.Marshal(pipeline)
	return string(output), true, err
}
