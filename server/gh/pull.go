package gh

import (
	"bytes"
	"fmt"
	"html/template"
	"regexp"
	"sort"
	"strings"
	"time"

	"ghnntp/nntp"
)

type FileChange struct {
	Path      string
	Additions int
	Deletions int
}

type Pull struct {
	RepoName string

	Number int
	Title  string
	Body   string
	Author struct {
		Name  string
		Login string
	}
	State          string
	URL            string
	BaseRefName    string
	HeadRefName    string
	HeadRepository struct {
		Name string
	}

	UpdatedAt string
	CreatedAt string

	MergedBy struct {
		Name  string
		Login string
	}
	MergedAt string

	Commits  []Commit
	Comments []Comment
	Files    []FileChange
	Reviews  []Review

	// internal
	articles []*nntp.Article
}

func replaceNonAlphanumeric(input string) string {
	reg := regexp.MustCompile("[^a-zA-Z0-9 ]+")
	return reg.ReplaceAllString(input, "")
}

func (p *Pull) GroupKey() string {
	cleanTitle := strings.ReplaceAll(replaceNonAlphanumeric(p.Title), " ", "-")
	return fmt.Sprintf("%s.%d.%s", p.HeadRepository.Name, p.Number, cleanTitle)
}

func (pr *Pull) genArticles() {
	articles := []*nntp.Article{
		pr.CreatedArticle(),
	}

	for _, c := range pr.Commits {
		articles = append(articles, c.ToArticle(pr.Number, pr.URL))
	}
	for _, c := range pr.Comments {
		articles = append(articles, c.ToArticle(pr.Number))
	}

	for _, r := range pr.Reviews {
		articles = append(articles, r.ToArticle(pr.Number, pr.URL))
	}

	if pr.MergedAt != "" {
		articles = append(articles, pr.MergedArticle())
	}

	sort.Slice(articles, func(i, j int) bool {
		return articles[i].TS.Before(articles[j].TS)
	})

	pr.articles = articles
}

func (pr *Pull) ToGroup() *nntp.Group {
	pr.genArticles()

	return &nntp.Group{
		Name:        pr.GroupKey(),
		Description: pr.Title,
		Posting:     nntp.PostingNotPermitted,
		Count:       int64(len(pr.articles)),
		Low:         1,
		High:        int64(len(pr.articles)),
	}
}

func (pr *Pull) GetArticles() []*nntp.Article {
	if pr.articles == nil {
		pr.genArticles()
	}
	return pr.articles
}

func execTemplate(tmpl string, obj any) string {
	t := template.Must(template.New("article").Parse(tmpl))

	var out bytes.Buffer
	if err := t.Execute(&out, obj); err != nil {
		panic(err)
	}

	return out.String()
}

const createdArticleTemplate = `
<html>
<body>
<h1>{{.Title}}</h1>

<p>{{.Author.Name}} created a pull request from <code>{{.HeadRefName}}</code> into <code>{{.BaseRefName}}</code></p>

<p><a href="{{.URL}}">Link</a></p>

{{if .Body}}
<h2>Body:</h2>
<blockquote>{{.Body}}</blockquote>
{{end}}

<h2>Changes:</h2>
<ul>
{{range .Files}}
<li><code>{{.Path}}</code> {{if .Additions}}<span style="color: green">+{{.Additions}}</span>{{end}}{{if .Deletions}}<span style="color: red">-{{.Deletions}}</span>{{end}}</li>
{{end}}
</ul>
</body>
</html>
`

func (pr Pull) CreatedArticle() *nntp.Article {
	ts, err := time.Parse(time.RFC3339, pr.CreatedAt)
	if err != nil {
		panic(err)
	}

	body := execTemplate(createdArticleTemplate, pr)

	return nntp.HTMLArticle{
		Headers: nntp.Headers{
			Date:      pr.CreatedAt,
			From:      pr.Author.Login,
			MessageID: fmt.Sprintf("%s.pr_created.%d", pr.HeadRepository.Name, pr.Number),
			Subject:   fmt.Sprintf("[#%d][PR created] %s", pr.Number, pr.Title),
		},
		Body: body,
		TS:   ts,
	}.Article()
}

const mergedArticleTemplate = `
<html>
<body>
<p>Pull request merged by {{.MergedBy.Name}} from <code>{{.HeadRefName}}</code> into <code>{{.BaseRefName}}</code></p>

<p><a href="{{.URL}}">Link</a></p>
</body>
</html>
`

func (pr Pull) MergedArticle() *nntp.Article {
	ts, err := time.Parse(time.RFC3339, pr.MergedAt)
	if err != nil {
		panic(err)
	}

	body := execTemplate(mergedArticleTemplate, pr)

	return nntp.HTMLArticle{
		Headers: nntp.Headers{
			Date:      pr.MergedAt,
			From:      pr.Author.Login,
			MessageID: fmt.Sprintf("%s.pr_merged.%d", pr.HeadRepository.Name, pr.Number),
			Subject:   fmt.Sprintf("[#%d][PR Merged] %s merged into %s", pr.Number, pr.MergedBy.Login, pr.BaseRefName),
		},
		Body: body,
		TS:   ts,
	}.Article()
}
