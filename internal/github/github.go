package github

import (
	"bytes"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/cli/go-gh/v2"
	api "github.com/cli/go-gh/v2/pkg/api"
)

type reviewRequest struct {
	Reviewers     []string `json:"reviewers"`
	TeamReviewers []string `json:"team_reviewers"`
}

func newReviewRequest(users, teams []string) reviewRequest {
	var request reviewRequest
	request.Reviewers = make([]string, len(users))
	copy(request.Reviewers, users)
	request.TeamReviewers = make([]string, len(teams))
	copy(request.TeamReviewers, teams)
	return request
}

func GetPullRequest() (pr PullRequest, err error) {
	stdout, stderr, err := gh.Exec("pr", "view", "--json",
		"id,number,state,isDraft,commits,comments,reviewRequests,headRepository,headRepositoryOwner")
	if err != nil {
		var buf bytes.Buffer
		if s := stdout.String(); s != "" {
			buf.WriteString("stdout: ")
			buf.WriteString(s)
		}
		if s := stderr.String(); s != "" {
			if buf.Len() > 0 {
				buf.WriteString("; ")
			}
			buf.WriteString("stderr: ")
			buf.WriteString(s)
		}
		return pr, fmt.Errorf("'gh pr view' failed: %s", buf.String())
	}
	if err = json.Unmarshal(stdout.Bytes(), &pr); err != nil {
		return pr, fmt.Errorf("failed to parse pr: %v", err)
	}
	return pr, nil
}

func GetPullRequestFromApi(owner, repo string, number uint64) (pr ApiPullRequest, err error) {
	client, err := api.DefaultRESTClient()
	if err != nil {
		return pr, fmt.Errorf("failed to create REST client: %v", err)
	}
	if err = client.Get(fmt.Sprintf("repos/%s/%s/pulls/%d", owner, repo, number), &pr); err != nil {
		return pr, fmt.Errorf("failed to get pull request from api: %v", err)
	}
	return pr, nil
}

func RequestReviews(owner, repo string, number uint64, users, teams []string) error {
	client, err := api.DefaultRESTClient()
	if err != nil {
		return fmt.Errorf("failed to create REST client: %v", err)
	}
	buf, err := json.Marshal(newReviewRequest(users, teams))
	if err != nil {
		return fmt.Errorf("failed to marshal review request: %v", err)
	}
	body := bytes.NewReader(buf)
	if err = client.Post(fmt.Sprintf("repos/%s/%s/pulls/%d/requested_reviewers", owner, repo, number), body, nil); err != nil {
		return fmt.Errorf("failed to post review request: %v", err)
	}
	return nil
}

func GetRepository() (repo Repository, err error) {
	stdout, stderr, err := gh.Exec("repo", "view", "--json", "url")
	if err != nil {
		return repo, fmt.Errorf("'gh repo view' failed: %s", stderr.String())
	}
	if err = json.Unmarshal(stdout.Bytes(), &repo); err != nil {
		return repo, fmt.Errorf("failed to parse repo: %v", err)
	}
	return repo, nil
}

func AddPrComment(path string) (string, error) {
	output, _, err := gh.Exec("pr", "comment", "-F", path)
	if err != nil {
		return "", fmt.Errorf("'gh pr comment' failed: %v", err)
	}
	return strings.TrimSpace(output.String()), nil
}
