package gh

import (
	"fmt"
	"time"

	"ghnntp/nntp"
)

type Review struct {
	ID     string
	Author struct {
		Login string
	}
	Body        string
	SubmittedAt string
	State       string

	URL string
}

const reviewArticleTemplate = `
<html>
<body>
<p>{{.Author.Login}} marked the pull request as <b>{{.State}}</b></p>

<p><a href="{{.URL}}">Link</a></p>

{{if .Body}}
<h2>Body:</h2>
<blockquote>
{{.Body}}
</blockquote>
{{end}}
</body>
</html>
`

func (r Review) ToArticle(number int, url string) *nntp.Article {
	ts, err := time.Parse(time.RFC3339, r.SubmittedAt)
	if err != nil {
		panic(err)
	}

	r.URL = url
	body := execTemplate(reviewArticleTemplate, r)

	return nntp.HTMLArticle{
		Headers: nntp.Headers{
			Date:      r.SubmittedAt,
			From:      r.Author.Login,
			MessageID: r.ID,
			Subject:   fmt.Sprintf("[#%d][PR reviewed] %s %s", number, r.Author.Login, r.State),
		},
		Body: body,
		TS:   ts,
	}.Article()
}
