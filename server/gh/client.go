package gh

import (
	"encoding/json"
	"fmt"
	"log"
	"os/exec"

	"github.com/rs/zerolog"
)

type Client struct {
	Logger zerolog.Logger
}

const fields = "number,title,author,url,state,body,commits,comments,baseRefName,headRefName,headRepository,files,updatedAt,createdAt,mergedAt,mergedBy,reviews"

func (c *Client) ListPRs(repoName string) []Pull {
	c.Logger.Debug().Str("repoName", repoName).Msg("Fetching PR list")

	out, err := exec.Command("gh", "-R", repoName, "pr", "list", "--json", fields).Output()
	if err != nil {
		panic(err)
	}

	var pulls []Pull

	err = json.Unmarshal(out, &pulls)
	if err != nil {
		panic(err)
	}

	for i := range pulls {
		pulls[i].RepoName = repoName
	}

	return pulls
}

func (c *Client) FetchPR(repoName string, number int) Pull {
	c.Logger.Debug().Str("repoName", repoName).Int("number", number).Msg("Fetching PR details")

	out, err := exec.Command("gh", "-R", repoName, "pr", "view", fmt.Sprintf("%d", number), "--json", fields).Output()
	if err != nil {
		panic(err)
	}

	var pull Pull
	err = json.Unmarshal(out, &pull)
	if err != nil {
		log.Fatal(string(out), err)
	}

	pull.RepoName = repoName

	return pull
}

func (c *Client) AddReviewComments(pull *Pull) {
	if len(pull.Reviews) == 0 {
		return
	}

	c.Logger.Debug().Str("repoName", pull.RepoName).Int("number", pull.Number).Msg("Fetching PR comments")

	endpoint := fmt.Sprintf("repos/%s/pulls/%d/comments", pull.RepoName, pull.Number)
	out, err := exec.Command("gh", "api", endpoint).Output()
	if err != nil {
		panic(err)
	}

	var comments []struct {
		User struct {
			Login string
		}
		UpdatedAt string `json:"updated_at"`
		Body      string
	}

	err = json.Unmarshal(out, &comments)
	if err != nil {
		panic(err)
	}

	for i, review := range pull.Reviews {
		for _, c := range comments {
			if review.Author.Login == c.User.Login && review.SubmittedAt == c.UpdatedAt {
				pull.Reviews[i].Body = c.Body
			}
		}
	}
}
