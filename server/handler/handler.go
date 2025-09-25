package handler

import (
	"strconv"
	"strings"

	"ghnntp/gh"
	"ghnntp/nntp"

	"github.com/rs/zerolog"
)

type Handler struct {
	RepoNames []string

	Logger zerolog.Logger

	Storage interface {
		Get(string) gh.Pull
		GetAll() map[string]gh.Pull
		Save(gh.Pull)
		BulkSave([]gh.Pull)
	}
	GithubClient interface {
		ListPRs(string) []gh.Pull
		FetchPR(string, int) gh.Pull
		AddReviewComments(pull *gh.Pull)
	}
}

func (h *Handler) Init() {
	prs := []gh.Pull{}
	for _, repoName := range h.RepoNames {
		prs = append(prs, h.GithubClient.ListPRs(repoName)...)
	}
	h.Storage.BulkSave(prs)
}

func (h *Handler) ListGroups(match string) ([]*nntp.Group, error) {
	rv := []*nntp.Group{}

	if match == "" {
		h.Init()
	}

	for name, pr := range h.Storage.GetAll() {
		if strings.Contains(name, match) {
			if match != "" {
				updatedPr := h.GithubClient.FetchPR(pr.RepoName, pr.Number)
				h.Storage.Save(updatedPr)

				rv = append(rv, updatedPr.ToGroup())
			} else {
				rv = append(rv, pr.ToGroup())
			}
		}
	}
	return rv, nil
}

func (h *Handler) GetGroup(name string) (*nntp.Group, error) {
	pr := h.Storage.Get(name)

	if pr.Number == 0 {
		return nil, nntp.ErrNoSuchGroup
	}

	updatedPR := h.GithubClient.FetchPR(pr.RepoName, pr.Number)
	h.GithubClient.AddReviewComments(&updatedPR)

	h.Storage.Save(updatedPR)

	return updatedPR.ToGroup(), nil
}

func (h *Handler) GetArticle(group *nntp.Group, id string) (*nntp.Article, error) {
	i, err := strconv.Atoi(id)
	if err != nil {
		return nil, nntp.ErrInvalidArticleNumber
	}
	i = i - 1

	pr := h.Storage.Get(group.Name)
	if pr.Number == 0 {
		return nil, nntp.ErrNoSuchGroup
	}

	articles := pr.GetArticles()

	if len(articles) <= i {
		return nil, nntp.ErrInvalidArticleNumber
	}

	a := articles[i]

	return a, nil
}

func (h *Handler) GetArticles(group *nntp.Group, from, to int64) ([]nntp.NumberedArticle, error) {
	pr := h.Storage.Get(group.Name)
	if pr.Number == 0 {
		return nil, nntp.ErrNoSuchGroup
	}

	h.Logger.Debug().Msgf("Getting articles from %d to %d", from, to)

	articles := pr.GetArticles()
	rv := []nntp.NumberedArticle{}
	for i, a := range articles {
		rv = append(rv, nntp.NumberedArticle{
			Num:     int64(i) + 1,
			Article: a,
		})
	}

	return rv, nil
}

func (h *Handler) AllowPost() bool {
	return false
}

func (h *Handler) Post(_ *nntp.Article) error {
	return nntp.ErrPostingNotPermitted
}

func (h *Handler) Authorized() bool {
	return true
}

func (h *Handler) Authenticate(user, pass string) (nntp.Backend, error) {
	return nil, nntp.ErrAuthRejected
}
