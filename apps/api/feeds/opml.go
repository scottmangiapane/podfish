package feeds

import (
	"encoding/xml"
	"io"

	"golang.org/x/net/html/charset"
)

type OPMLFeed struct {
	Title string
	RSS   string
}

type outline struct {
	Text     string    `xml:"text,attr"`
	Title    string    `xml:"title,attr"`
	XMLURL   string    `xml:"xmlUrl,attr"`
	Children []outline `xml:"outline"`
}

// ParseOPML returns every feed in the file, including ones inside of folders.
func ParseOPML(r io.Reader) ([]OPMLFeed, error) {
	var doc struct {
		XMLName  xml.Name  `xml:"opml"`
		Outlines []outline `xml:"body>outline"`
	}
	decoder := xml.NewDecoder(r)
	decoder.CharsetReader = charset.NewReaderLabel
	decoder.Strict = false
	if err := decoder.Decode(&doc); err != nil {
		return nil, &Error{"That file is not a valid OPML file"}
	}

	var feeds []OPMLFeed
	var walk func(outlines []outline)
	walk = func(outlines []outline) {
		for _, o := range outlines {
			if o.XMLURL != "" {
				title := o.Title
				if title == "" {
					title = o.Text
				}
				feeds = append(feeds, OPMLFeed{Title: PlainText(title), RSS: o.XMLURL})
			}
			walk(o.Children)
		}
	}
	walk(doc.Outlines)
	return feeds, nil
}
