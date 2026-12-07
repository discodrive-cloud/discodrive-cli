package main

import (
	"bytes"
	"flag"
	"strings"
	"testing"

	"github.com/discodrive-cloud/discodrive-cli/internal/i18n"
)

func TestUsageListsSubcommandsAndFlags(t *testing.T) {
	i18n.SetActive("en")
	fs := flag.NewFlagSet("dd-mcp", flag.ContinueOnError)
	fs.Bool("allow-changes", false, "allow changes")
	var buf bytes.Buffer
	printUsage(&buf, fs)
	out := buf.String()
	for _, want := range []string{"login", "logout", "setup-claude", "print-config", "--version", "-allow-changes"} {
		if !strings.Contains(out, want) {
			t.Errorf("usage is missing %q:\n%s", want, out)
		}
	}
	if strings.Contains(out, "mcp.main.usage.") || strings.Contains(out, "cmd.") {
		t.Errorf("usage has an untranslated key:\n%s", out)
	}
}
