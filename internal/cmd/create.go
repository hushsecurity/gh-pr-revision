package cmd

import (
	"bytes"
	"fmt"
	"os"
	"strings"

	"github.com/cli/cli/v2/pkg/iostreams"
	"github.com/hushsecurity/gh-pr-revision/internal/git"
	"github.com/hushsecurity/gh-pr-revision/internal/github"
	"github.com/hushsecurity/gh-pr-revision/internal/message"
	"github.com/hushsecurity/gh-pr-revision/internal/revision"
)

type CreateArgs struct {
	Commitish    string   `arg:"-c, --commitish" help:"a commitish to associate the revision with (HEAD if omitted)"`
	Edit         bool     `arg:"-e, --editor" help:"open an editor to add revision comment"`
	Message      string   `arg:"-m, --message" help:"add this as revision comment"`
	MessageFile  string   `arg:"-F, --message-file" help:"read revision comment from this file ('-' for stdin)"`
	UserReviewer []string `arg:"-r, --reviewer,separate" help:"add user reviewers to the pull-request (comma-separated)"`
	TeamReviewer []string `arg:"-t, --team-reviewer,separate" help:"add a team reviewer to the pull-request"`
	NoReview     bool     `arg:"-n, --no-review" help:"do not send review requests"`
}

const separator = ", "

func (a *CreateArgs) GetHash() (string, error) {
	if len(a.Commitish) > 0 {
		return git.RevParse(a.Commitish)
	}
	return git.RevParse("HEAD")
}

func (a *CreateArgs) userReviewers() (logins []string) {
	for _, value := range a.UserReviewer {
		for login := range strings.SplitSeq(value, ",") {
			logins = append(logins, strings.TrimSpace(login))
		}
	}
	return logins
}

func (a *CreateArgs) resolveMessage() error {
	if len(a.MessageFile) == 0 {
		return nil
	}

	if len(a.Message) > 0 {
		return fmt.Errorf("-m and -F are mutually exclusive")
	}

	if a.MessageFile == "-" && a.Edit {
		return fmt.Errorf("-F - cannot be combined with -e")
	}

	text, err := message.ReadFile(a.MessageFile)
	if err != nil {
		return err
	}

	if len(text) == 0 && !a.Edit {
		return fmt.Errorf("empty revision comment in '%s': aborted", a.MessageFile)
	}

	a.Message = text

	return nil
}

func checkPrState(pr github.PullRequest) error {
	if pr.IsDraft {
		return fmt.Errorf("pr is draft")
	}
	if pr.State != "OPEN" {
		return fmt.Errorf("pr is not open")
	}
	if len(pr.Commits) == 0 {
		return fmt.Errorf("pr has no commits")
	}
	return nil
}

func checkGitState(pr github.PullRequest, hash string) error {
	if pr.Commits[len(pr.Commits)-1].Oid != hash {
		return fmt.Errorf("%s is not pr tip", hash)
	}
	return nil
}

func checkRevisionsState(revisions []revision.Revision, hash string) error {
	for _, v := range revisions {
		if v.Hash == hash {
			return fmt.Errorf("%s already has revision %d", hash, v.Number)
		}
	}
	return nil
}

func newRevision(hash string, pr github.PullRequest, revisions []revision.Revision, body string) (rev revision.Revision, err error) {
	baseHash, err := git.RevParse(fmt.Sprintf("%s^", pr.Commits[0].Oid))
	if err != nil {
		return rev, err
	}
	var number uint64 = 1
	if len(revisions) > 0 {
		number = revisions[len(revisions)-1].Number + 1
	}

	return revision.Revision{Number: number, Hash: hash, BaseHash: baseHash, Comment: body}, nil
}

func link(url string, from, to int, base, hash string) string {
	return fmt.Sprintf("[%d..%d](%s/compare/%s..%s)", from, to, url, base, hash)
}

func linkFromRevisions(url string, from, to revision.Revision) string {
	return link(url, int(from.Number), int(to.Number), from.Hash, to.Hash)
}

func linkLines(newRevision revision.Revision, revisions []revision.Revision) (links []string, err error) {
	repo, err := github.GetRepository()
	if err != nil {
		return nil, err
	}

	revisions = append(revisions, newRevision)

	if len(revisions) == 1 {
		links = append(links, link(repo.Url, 0, 1, newRevision.BaseHash, newRevision.Hash))
		return links, nil
	}

	last := len(revisions) - 1
	for i := len(revisions) - 2; i >= 0; i -= 1 {
		next := i + 1
		var line []string
		line = append(line, linkFromRevisions(repo.Url, revisions[i], revisions[next]))
		if next != last {
			line = append(line, linkFromRevisions(repo.Url, revisions[i], revisions[last]))
		}
		links = append(links, strings.Join(line, separator))
	}

	var line []string
	line = append(line, link(repo.Url, 0, int(revisions[0].Number), revisions[0].BaseHash, revisions[0].Hash))
	line = append(line, link(repo.Url, 0, int(revisions[last].Number), revisions[0].BaseHash, revisions[last].Hash))
	links = append(links, strings.Join(line, separator))

	return links, nil
}

func reviewersLine(rev revision.Revision) string {
	var reviewers []string
	for _, login := range rev.UserReviewers {
		reviewers = append(reviewers, fmt.Sprintf("@%s", login))
	}
	for _, slug := range rev.TeamReviewers {
		reviewers = append(reviewers, fmt.Sprintf("@%s", slug))
	}
	return strings.Join(reviewers, " ")
}

func newPrComment(args CreateArgs, newRevision revision.Revision, revisions []revision.Revision) (path string, err error) {
	links, err := linkLines(newRevision, revisions)
	if err != nil {
		return "", err
	}

	var buf bytes.Buffer
	fmt.Fprintf(&buf, "Revision %d\n", newRevision.Number)
	fmt.Fprintf(&buf, "---\n")

	if len(newRevision.Comment) > 0 {
		fmt.Fprintf(&buf, "%s", revision.EncodeBody(newRevision.Comment))
	}

	fmt.Fprintf(&buf, "**Compare**\n")
	for _, l := range links {
		fmt.Fprintf(&buf, "- %s\n", l)
	}
	fmt.Fprintf(&buf, "\n")

	if !args.NoReview {
		reviewers := reviewersLine(newRevision)
		if len(reviewers) > 0 {
			fmt.Fprintf(&buf, "**CC** %s\n", reviewers)
		}
		fmt.Fprintf(&buf, "\n")
	}

	fmt.Fprintf(&buf, "\n")

	encoded, err := revision.Encode(newRevision)
	if err != nil {
		return "", fmt.Errorf("failed to encode revision: %v", err)
	}
	fmt.Fprintf(&buf, "%s", encoded)

	tmpFile, err := os.CreateTemp("", "gh-pr-revision.*.md")
	if err != nil {
		return "", fmt.Errorf("failed to create temporary file: %v", err)
	}
	defer func() {
		_ = tmpFile.Close()
		if err != nil {
			_ = os.Remove(tmpFile.Name())
		}
	}()

	_, err = tmpFile.Write(buf.Bytes())
	if err != nil {
		return "", fmt.Errorf("failed to write comment file: %v", err)
	}

	return tmpFile.Name(), nil
}

func CreateRevision(args CreateArgs) error {
	ioStreams := iostreams.System()
	ioStreams.StartProgressIndicator()
	defer ioStreams.StopProgressIndicator()

	if err := args.resolveMessage(); err != nil {
		return err
	}

	hash, err := args.GetHash()
	if err != nil {
		return err
	}

	pr, err := github.GetPullRequest()
	if err != nil {
		return err
	}

	if err = checkPrState(pr); err != nil {
		return err
	}

	if err = checkGitState(pr, hash); err != nil {
		return err
	}

	revisions, err := revision.Parse(pr)
	if err != nil {
		return err
	}

	if err = checkRevisionsState(revisions, hash); err != nil {
		return err
	}

	var body string
	if args.Edit {
		ioStreams.StopProgressIndicator()
		if body, err = message.Edit(ioStreams, args.Message); err != nil {
			return err
		}
		ioStreams.StartProgressIndicator()
		if len(body) == 0 {
			return fmt.Errorf("empty revision comment: aborted")
		}
	} else {
		body = args.Message
	}

	newRev, err := newRevision(hash, pr, revisions, body)
	if err != nil {
		return err
	}

	apiPr, err := github.GetPullRequestFromApi(pr.Owner.Login, pr.Repository.Name, pr.Number)
	if err != nil {
		return err
	}

	newRev.ExtendReviewers(revisions...)
	newRev.ExtendReviewersFromApi(apiPr)
	newRev.ExtendUserReviewers(args.userReviewers()...)
	newRev.ExtendTeamReviewers(args.TeamReviewer...)

	path, err := newPrComment(args, newRev, revisions)
	if err != nil {
		return err
	}
	defer os.Remove(path)

	out, err := github.AddPrComment(path)
	if err != nil {
		return err
	}

	if !args.NoReview {
		if err := github.RequestReviews(pr.Owner.Login, pr.Repository.Name, pr.Number, newRev.UserReviewers, newRev.TeamReviewers); err != nil {
			return err
		}
	}

	ioStreams.StopProgressIndicator()

	fmt.Printf("Revision %d\n", newRev.Number)
	fmt.Printf("%s\n", out)

	return nil
}
