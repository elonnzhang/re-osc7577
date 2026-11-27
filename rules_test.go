package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestAddRuleAcceptsHandEditedStandaloneJSON(t *testing.T) {
	path := filepath.Join(t.TempDir(), "re.lua")
	original := "-- Local rules\n\nlocal rules = rex.json.decode( [=[\n" +
		`{"rules":[{"dirs":["/workspace/manual"],"argv":["herdr"],"id":"my_herdr"}],"binary":"/opt/bin/re"}` +
		"\n]=]" + standaloneFooter + "-- End of local rules\n"
	if err := os.WriteFile(path, []byte(original), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := addRule(path, standaloneSource, "/opt/bin/re", []string{"herdr"}, "/workspace/added"); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	got := string(data)
	for _, want := range []string{"-- Local rules", "-- End of local rules", "/workspace/manual", "/workspace/added", "my_herdr"} {
		if !strings.Contains(got, want) {
			t.Errorf("rewritten rules lost %q: %s", want, got)
		}
	}
}

func TestAddRuleRejectsInvalidStandaloneEdits(t *testing.T) {
	valid := strings.Join([]string{standaloneHeader + "[=[", `{"binary":"/opt/bin/re","rules":[{"id":"manual","argv":["herdr"],"dirs":["/workspace"]}]}`, "]=]" + standaloneFooter}, "\n")
	for name, contents := range map[string]string{
		"bad JSON":      strings.Replace(valid, `"/workspace"`, `"/workspace",`, 1),
		"root dir":      strings.Replace(valid, `"/workspace"`, `"/"`, 1),
		"unknown field": strings.Replace(valid, `"id":`, `"flags":[],"id":`, 1),
		"custom Lua":    valid + "print('custom')\n",
	} {
		t.Run(name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "re.lua")
			if err := os.WriteFile(path, []byte(contents), 0o600); err != nil {
				t.Fatal(err)
			}
			if _, err := addRule(path, standaloneSource, "/opt/bin/re", []string{"herdr"}, "/new"); err == nil {
				t.Fatal("accepted an invalid edit")
			}
			data, err := os.ReadFile(path)
			if err != nil || string(data) != contents {
				t.Fatalf("rejected file was changed: %s, %v", data, err)
			}
		})
	}
}
