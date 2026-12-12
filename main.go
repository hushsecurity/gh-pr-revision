package main

import (
	_ "embed"
	"fmt"
	"os"

	"github.com/alexflint/go-arg"
	"github.com/hushsecurity/gh-pr-revision/internal/cmd"
)

//go:embed version.txt
var version string

type Args struct {
	Create   *cmd.CreateArgs `arg:"subcommand:create" help:"create revision"`
	Diff     *cmd.DiffArgs   `arg:"subcommand:diff" help:"compare revisions with 'git diff'"`
	DiffTool *cmd.DiffArgs   `arg:"subcommand:difftool" help:"compare revisions with 'git difftool'"`
	List     *cmd.ListArgs   `arg:"subcommand:list" help:"list revisions"`
	Show     *cmd.ShowArgs   `arg:"subcommand:show" help:"show revision"`
}

func (Args) Description() string {
	return "GitHub CLI extension for pull request revisions"
}

func (Args) Version() string {
	return version
}

func main() {
	var args Args

	p, err := arg.NewParser(arg.Config{}, &args)
	if err != nil {
		panic(fmt.Sprintf("bad Args definition: %v", err))
	}

	err = p.Parse(os.Args[1:])
	switch {
	case err == arg.ErrHelp: // found "--help" on command line
		_ = p.WriteHelpForSubcommand(os.Stdout, p.SubcommandNames()...)
		os.Exit(0)
	case err == arg.ErrVersion: // found "--version" on command line
		fmt.Println(args.Version())
		os.Exit(0)
	case err != nil:
		fmt.Fprintf(os.Stderr, "error: failed to parse args: %v\n", err)
		_ = p.WriteUsageForSubcommand(os.Stderr, p.SubcommandNames()...)
		os.Exit(1)
	}

	if p.Subcommand() == nil {
		p.WriteUsage(os.Stderr)
		os.Exit(1)
	}

	switch {
	case args.Create != nil:
		err = cmd.CreateRevision(*args.Create)
	case args.Diff != nil:
		err = cmd.DiffRevisions(*args.Diff, "diff")
	case args.DiffTool != nil:
		err = cmd.DiffRevisions(*args.DiffTool, "difftool")
	case args.List != nil:
		err = cmd.ListRevisions(*args.List)
	case args.Show != nil:
		err = cmd.ShowRevision(*args.Show)
	}

	if err != nil {
		fmt.Fprintf(os.Stderr, "error: %v", err)
		os.Exit(1)
	}
}
