package cmd

import (
	"fmt"
	"os"

	"github.com/cli/cli/v2/pkg/iostreams"
	"github.com/hushsecurity/gh-pr-revision/internal/github"
	"github.com/hushsecurity/gh-pr-revision/internal/revision"
)

type ListArgs struct {
	Verbose bool `arg:"-v, --verbose" help:"enable verbose mode"`
}

func ListRevisions(args ListArgs) error {
	ioStreams := iostreams.System()
	ioStreams.StartProgressIndicator()
	defer ioStreams.StopProgressIndicator()

	pr, err := github.GetPullRequest()
	if err != nil {
		return err
	}

	revisions, err := revision.Parse(pr)
	if err != nil {
		return fmt.Errorf("failed to parse revisions: %v", err)
	}

	ioStreams.StopProgressIndicator()

	for _, r := range revisions {
		r.Dump(os.Stdout, args.Verbose)
		if args.Verbose {
			fmt.Fprintf(os.Stdout, "\n")
		}
	}

	return nil
}
