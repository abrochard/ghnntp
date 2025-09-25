package gh

import (
	"fmt"
	"time"

	"ghnntp/nntp"
)

type Commit struct {
	OID             string
	MessageHeadline string
	Authors         []struct {
		Name  string
		Login string
		Email string
	}
	CommittedDate string
}

func (c Commit) ToArticle(prNumber int, url string) *nntp.Article {
	// format "2025-06-04T22:35:35Z"
	ts, err := time.Parse(time.RFC3339, c.CommittedDate)
	if err != nil {
		panic(err)
	}

	body := fmt.Sprintf("%s\n\n%s/commits/%s", c.MessageHeadline, url, c.OID)

	return nntp.TextArticle{
		Headers: nntp.Headers{
			Date:      c.CommittedDate,
			From:      c.Authors[0].Login,
			MessageID: c.OID,
			Subject:   fmt.Sprintf("[#%d][Commit] %s", prNumber, c.MessageHeadline),
		},
		Body: body,
		TS:   ts,
	}.Article()
}
