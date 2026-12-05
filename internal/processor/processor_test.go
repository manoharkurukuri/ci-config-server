package processor

import (
	"github.com/manoharkurukuri/ci-config-server/internal/model"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestProcess(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "test.libsonnet"), []byte(`{ message: 'hello' }`), 0600); err != nil {
		t.Fatal(err)
	}
	p, err := New(dir, "environment:\n  CI: 'true'\n  A: global\n")
	if err != nil {
		t.Fatal(err)
	}
	t.Run("jsonnet first and imports", func(t *testing.T) {
		files, mode, err := p.Process([]model.Config{{Name: ".woodpecker.yaml", Data: "broken yaml"}, {Name: ".drone.jsonnet", Data: `local lib=import 'test.libsonnet'; {steps:[{name:'hello',image:'alpine',commands:['echo '+lib.message]}]}`}})
		if err != nil || mode != "jsonnet" || len(files) != 1 || !strings.Contains(files[0].Data, "echo hello") {
			t.Fatalf("%v %s %v", files, mode, err)
		}
	})
	t.Run("imports restricted", func(t *testing.T) {
		_, _, err := p.Process([]model.Config{{Name: ".drone.jsonnet", Data: `importstr '/etc/passwd'`}})
		if err == nil {
			t.Fatal("unexpected import success")
		}
	})
	t.Run("merge priority", func(t *testing.T) {
		input := "x-step-defaults:\n  environment:\n    A: override\nsteps:\n- name: test\n  image: alpine\n  environment:\n    CI: 'false'\n"
		files, mode, err := p.Process([]model.Config{{Name: ".woodpecker.yaml", Data: input}})
		if err != nil || mode != "yaml-merged" {
			t.Fatalf("%s %v", mode, err)
		}
		m, err := parseMap(files[0].Data)
		if err != nil {
			t.Fatal(err)
		}
		env := m["steps"].([]any)[0].(map[string]any)["environment"].(map[string]any)
		if env["A"] != "override" || env["CI"] != "false" || strings.Contains(files[0].Data, "x-step-defaults") {
			t.Fatalf("bad merge: %v", m)
		}
	})
	t.Run("passthrough", func(t *testing.T) {
		input := "steps:\n- name: test\n  image: alpine\n  environment:\n    CI: 'false'\n    A: existing\n"
		files, mode, err := p.Process([]model.Config{{Name: ".woodpecker.yaml", Data: input}})
		if err != nil || mode != "passthrough" || files[0].Data != input {
			t.Fatalf("%s %v", mode, err)
		}
	})
	t.Run("no files", func(t *testing.T) {
		files, mode, err := p.Process(nil)
		if err != nil || mode != "passthrough" || files == nil || len(files) != 0 {
			t.Fatal("expected empty non-nil response")
		}
	})
	t.Run("bad yaml", func(t *testing.T) {
		_, _, err := p.Process([]model.Config{{Name: ".woodpecker.yaml", Data: "steps: wrong"}})
		if err == nil {
			t.Fatal("expected error")
		}
	})
	t.Run("bad jsonnet", func(t *testing.T) {
		_, _, err := p.Process([]model.Config{{Name: ".drone.jsonnet", Data: "not valid"}})
		if err == nil {
			t.Fatal("expected error")
		}
	})
}

func TestFrontendExample(t *testing.T) {
	p, err := New("../../libsonnets", "")
	if err != nil {
		t.Fatal(err)
	}
	src, err := os.ReadFile("../../examples/frontend.drone.jsonnet")
	if err != nil {
		t.Fatal(err)
	}
	for _, enabled := range []bool{false, true} {
		s := string(src)
		if enabled {
			s = strings.Replace(s, "publish: false", "publish: true", 1)
		}
		files, _, err := p.Process([]model.Config{{Name: ".drone.jsonnet", Data: s}})
		if err != nil {
			t.Fatal(err)
		}
		m, err := parseMap(files[0].Data)
		if err != nil {
			t.Fatal(err)
		}
		count := 4
		if enabled {
			count = 6
		}
		if len(m["steps"].([]any)) != count {
			t.Fatal("wrong step count")
		}
	}
}
