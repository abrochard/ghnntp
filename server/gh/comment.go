package gh

import (
	"fmt"
	"time"

	"ghnntp/nntp"
)

type Comment struct {
	ID     string
	Author struct {
		Login string
	}
	Body      string
	URL       string
	CreatedAt string
}

func (c Comment) ToArticle(number int) *nntp.Article {
	ts, err := time.Parse(time.RFC3339, c.CreatedAt)
	if err != nil {
		panic(err)
	}

	body := fmt.Sprintf("%s\n\n%s", c.Body, c.URL)

	return nntp.TextArticle{
		Headers: nntp.Headers{
			Date:      c.CreatedAt,
			From:      c.Author.Login,
			MessageID: c.ID,
			Subject:   fmt.Sprintf("[#%d][Comment] %s", number, c.Body),
		},
		Body: body,
		TS:   ts,
	}.Article()
}
