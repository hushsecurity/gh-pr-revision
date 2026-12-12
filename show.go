package main

import (
	"fmt"
	"os"

	"github.com/cli/cli/v2/pkg/iostreams"
	"github.com/hushsecurity/gh-pr-revision/internal/github"
	"github.com/hushsecurity/gh-pr-revision/internal/revision"
)

func showRevision(args ShowArgs) error {
	ioStreams := iostreams.System()
	ioStreams.StartProgressIndicator()
	defer ioStreams.StopProgressIndicator()

	pr, err := github.GetPullRequest()
	if err != nil {
		return err
	}

	revisions, err := revision.Parse(pr)
	if err != nil {
		return err
	}

	ioStreams.StopProgressIndicator()

	for _, r := range revisions {
		if r.Number == args.Number {
			r.Dump(os.Stdout, true)
			return nil
		}
	}

	return fmt.Errorf("revision %d not found", args.Number)
}
