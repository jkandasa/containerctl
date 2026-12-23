package render

import (
	"bytes"
	"strings"
	"testing"
)

func TestStatusPortsColumn(t *testing.T) {
	entries := []StatusEntry{{
		Name:  "web",
		Image: "nginx:1.27",
		State: "running",
		Ports: []PortEntry{{HostPort: "8080", ContainerPort: "80", Protocol: "tcp"}},
		Sync:  "ok",
	}}

	var hidden bytes.Buffer
	Status(&hidden, entries, FormatConsole, NoColors(), false)
	if strings.Contains(hidden.String(), "PORTS") || strings.Contains(hidden.String(), "8080:80") {
		t.Fatalf("ports shown by default:\n%s", hidden.String())
	}
	if !strings.Contains(hidden.String(), "NAME") || !strings.Contains(hidden.String(), "web") {
		t.Fatalf("status table missing:\n%s", hidden.String())
	}

	var shown bytes.Buffer
	Status(&shown, entries, FormatConsole, NoColors(), true)
	if !strings.Contains(shown.String(), "PORTS") || !strings.Contains(shown.String(), "8080:80") {
		t.Fatalf("ports hidden with --port:\n%s", shown.String())
	}

	// JSON and YAML keep ports either way; the flag only changes the console table.
	var js bytes.Buffer
	Status(&js, entries, FormatJSON, NoColors(), false)
	if !strings.Contains(js.String(), `"ports"`) || !strings.Contains(js.String(), `"8080"`) {
		t.Fatalf("json dropped ports:\n%s", js.String())
	}
}
