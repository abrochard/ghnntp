package nntp


import (
	"io"
	"net/textproto"
	"strings"
	"time"
)


// Group represents a usenet newsgroup.
type Group struct {
	Name        string
	Description string
	Count       int64
	High        int64
	Low         int64
	Posting     PostingStatus
}

// An Article that may appear in one or more groups.
type Article struct {
	// The article's headers
	Header textproto.MIMEHeader
	// The article's body
	Body io.Reader
	// Number of bytes in the article body (used by OVER/XOVER)
	Bytes int
	// Number of lines in the article body (used by OVER/XOVER)
	Lines int

	TS time.Time
}

// MessageID provides convenient access to the article's Message ID.
func (a *Article) MessageID() string {
	return a.Header.Get("Message-ID")
}

// A NumberedArticle provides local sequence nubers to articles When
// listing articles in a group.
type NumberedArticle struct {
	Num     int64
	Article *Article
}

type Headers struct {
	Date        string
	From        string
	MessageID   string
	NewsGroup   string
	Path        string
	Subject     string
	ContentType string

	Extra map[string]string
}

func (h Headers) MIME() textproto.MIMEHeader {
	if h.NewsGroup == "" {
		h.NewsGroup = "Github"
	}
	if h.Path == "" {
		h.Path = "ghnntp"
	}

	mimeHeaders := textproto.MIMEHeader(map[string][]string{
			"Date":         {h.Date},
			"From":         {h.From},
			"Message-ID":   {h.MessageID},
			"Newsgroup":    {h.NewsGroup},
			"Path":         {h.Path},
			"Subject":      {h.Subject},
			"Content-Type": {h.ContentType},
	})

	for k,v := range h.Extra {
		mimeHeaders.Add(k,v)
	}

	return mimeHeaders
}

type TextArticle struct {
	Headers Headers
	Body    string
	TS      time.Time
}

func (a TextArticle) Article() *Article {
	a.Headers.ContentType = "text/plain; charset=UTF-8"

	return &Article{
		Header: a.Headers.MIME(),
		Body:  strings.NewReader(a.Body),
		Bytes: len(a.Body),
		Lines: strings.Count(a.Body, "\n"),
		TS:    a.TS,
	}
}

type HTMLArticle struct{
	Headers Headers
	Body string
	TS time.Time
}

func (a HTMLArticle) Article() *Article {
	a.Headers.ContentType = "text/html; charset=UTF-8"

	// TODO a better job at counting lines maybe
	return &Article{
		Header: a.Headers.MIME(),
		Body: strings.NewReader(a.Body),
		Bytes: len(a.Body),
		Lines: strings.Count(a.Body, "\n"),
		TS: a.TS,
	}
}
