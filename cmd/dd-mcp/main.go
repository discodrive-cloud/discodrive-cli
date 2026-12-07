// Command dd-mcp is the DiscoDrive MCP server (stdio).
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"

	"github.com/discodrive-cloud/discodrive-cli/internal/buildinfo"
	"github.com/discodrive-cloud/discodrive-cli/internal/ddmcp"
	"github.com/discodrive-cloud/discodrive-cli/internal/i18n"
)

func main() {
	// Language from the environment (DISCODRIVE_LANG/LC_ALL/LANG) — for subcommands and as a base;
	// for the server run it is overridden by the --lang flag below.
	i18n.SetActive(i18n.Resolve("", os.Getenv))

	if len(os.Args) == 2 && (os.Args[1] == "--version" || os.Args[1] == "version") {
		fmt.Printf("dd-mcp %s\n", buildinfo.Version())
		return
	}

	// Subcommands: dd-mcp is self-contained and does not require dd-cli to be installed.
	if len(os.Args) > 1 && isSubcommand(os.Args[1]) {
		var err error
		switch os.Args[1] {
		case "login":
			err = ddmcp.Login(context.Background(), os.Args[2:], os.Stdout, os.Stderr)
		case "logout":
			err = ddmcp.Logout(context.Background(), os.Args[2:], os.Stdout, os.Stderr)
		case "setup-claude":
			err = ddmcp.SetupClaude(context.Background(), os.Args[2:], os.Stdout, os.Stderr)
		case "print-config":
			err = ddmcp.PrintConfig(context.Background(), os.Args[2:], os.Stdout, os.Stderr)
		}
		if err != nil {
			if errors.Is(err, flag.ErrHelp) {
				return // help has already been printed by the FlagSet
			}
			fmt.Fprintf(os.Stderr, "dd-mcp: %v\n", err)
			os.Exit(1)
		}
		return
	}

	allowChanges := flag.Bool("allow-changes", false, i18n.T("mcp.main.flag.allow_changes"))
	profile := flag.String("profile", "", i18n.T("mcp.main.flag.profile"))
	httpAddr := flag.String("http", "", i18n.T("mcp.main.flag.http"))
	httpToken := flag.String("http-token", "", i18n.T("mcp.main.flag.http_token"))
	lang := flag.String("lang", "", i18n.T("mcp.main.flag.lang"))
	flag.Usage = func() { printUsage(flag.CommandLine.Output(), flag.CommandLine) }
	if len(os.Args) == 2 && os.Args[1] == "help" {
		printUsage(os.Stdout, flag.CommandLine)
		return
	}
	flag.Parse()

	// The --lang flag overrides the environment language for the server output.
	i18n.SetActive(i18n.Resolve(*lang, os.Getenv))

	var err error
	if *httpAddr != "" {
		token := *httpToken
		if token == "" {
			token = os.Getenv("DISCODRIVE_HTTP_TOKEN")
		}
		err = ddmcp.RunHTTP(context.Background(), *allowChanges, *profile, *httpAddr, token)
	} else {
		err = ddmcp.Run(context.Background(), *allowChanges, *profile)
	}
	if err != nil {
		fmt.Fprintf(os.Stderr, "dd-mcp: %v\n", err)
		os.Exit(1)
	}
}

// subcommands are the setup commands handled before the server flags are parsed;
// summaries reuse the dd-cli catalog keys of the same commands.
var subcommands = []struct{ name, summary string }{
	{"login", "cmd.login.summary"},
	{"logout", "cmd.logout.summary"},
	{"setup-claude", "cmd.setup_claude.summary"},
	{"print-config", "cmd.print_config.summary"},
}

func isSubcommand(name string) bool {
	for _, c := range subcommands {
		if c.name == name {
			return true
		}
	}
	return false
}

// printUsage is the top-level help: how to run the server, the setup subcommands
// (the flag package alone would list only the server flags), then the server flags.
func printUsage(w io.Writer, fs *flag.FlagSet) {
	fmt.Fprintln(w, i18n.T("mcp.main.usage.tagline"))
	fmt.Fprintln(w)
	fmt.Fprintln(w, i18n.T("ui.usage_label"))
	fmt.Fprintln(w, i18n.T("mcp.main.usage.server_line"))
	fmt.Fprintln(w, i18n.T("mcp.main.usage.command_line"))
	fmt.Fprintln(w)
	fmt.Fprintln(w, i18n.T("ui.commands_label"))
	for _, c := range subcommands {
		fmt.Fprintf(w, "  %-14s %s\n", c.name, i18n.T(c.summary))
	}
	fmt.Fprintf(w, "  %-14s %s\n", "--version", i18n.T("mcp.main.usage.version"))
	fmt.Fprintln(w)
	fmt.Fprintln(w, i18n.T("mcp.main.usage.server_flags_label"))
	out := fs.Output()
	fs.SetOutput(w)
	fs.PrintDefaults()
	fs.SetOutput(out)
	fmt.Fprintln(w)
	fmt.Fprintln(w, i18n.T("mcp.main.usage.more"))
}
