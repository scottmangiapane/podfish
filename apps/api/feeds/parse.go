package feeds

import (
	"bytes"
	"net/url"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/microcosm-cc/bluemonday"
	"github.com/mmcdole/gofeed"

	"podfish/api/models"
)

var (
	descriptionPolicy = newDescriptionPolicy()
	textPolicy        = bluemonday.StrictPolicy()
)

type parsedFeed struct {
	title       string
	author      string
	description string
	imageURL    string
	episodes    []models.Episode // PublishedAt is zero if the feed has no usable date
}

// Descriptions come from strangers, so only basic formatting is kept.
func newDescriptionPolicy() *bluemonday.Policy {
	policy := bluemonday.NewPolicy()
	policy.AllowElements("b", "blockquote", "br", "div", "em", "h1", "h2", "h3", "h4", "h5", "h6", "i", "li", "ol", "p", "strong", "ul")
	policy.AllowAttrs("href").OnElements("a")
	policy.AllowURLSchemes("http", "https", "mailto")
	policy.RequireNoFollowOnLinks(true)
	policy.RequireNoReferrerOnLinks(true)
	return policy
}

// CleanDescription only keeps basic formatting.
func CleanDescription(html string) string { return descriptionPolicy.Sanitize(html) }

func parse(body []byte) (*parsedFeed, error) {
	feed, err := gofeed.NewParser().Parse(bytes.NewReader(body))
	if err != nil {
		return nil, errNotAFeed
	}

	parsed := &parsedFeed{
		title:       PlainText(feed.Title),
		description: descriptionPolicy.Sanitize(feed.Description),
	}
	if feed.Image != nil {
		parsed.imageURL = HTTPURL(feed.Image.URL)
	}
	if feed.ITunesExt != nil {
		parsed.author = PlainText(feed.ITunesExt.Author)
		if image := HTTPURL(feed.ITunesExt.Image); image != "" {
			parsed.imageURL = image
		}
	}

	seen := map[string]bool{}
	hasVideo := false
	for _, item := range feed.Items {
		episode := parseEpisode(item)
		hasVideo = hasVideo || slices.ContainsFunc(item.Enclosures, isVideo)
		if episode.AudioURL == "" || seen[episode.GUID] {
			continue
		}
		seen[episode.GUID] = true
		parsed.episodes = append(parsed.episodes, episode)
	}
	if hasVideo && len(parsed.episodes) == 0 {
		return nil, errOnlyVideo
	}
	return parsed, nil
}

func parseEpisode(item *gofeed.Item) models.Episode {
	episode := models.Episode{
		GUID:        strings.TrimSpace(item.GUID),
		Title:       PlainText(item.Title),
		Description: descriptionPolicy.Sanitize(longest(item.Description, item.Content)),
	}
	for _, enclosure := range item.Enclosures {
		// Some feeds leave out the type, but video is never playable here.
		if !isVideo(enclosure) && !strings.HasPrefix(enclosure.Type, "image/") {
			episode.AudioURL = HTTPURL(enclosure.URL)
			break
		}
	}
	if episode.GUID == "" {
		episode.GUID = episode.AudioURL
	}
	episode.PublishedAt = parseDate(item)
	if item.ITunesExt != nil {
		episode.Duration = parseDuration(item.ITunesExt.Duration)
		episode.ImageURL = HTTPURL(item.ITunesExt.Image)
	}
	return episode
}

func isVideo(enclosure *gofeed.Enclosure) bool { return strings.HasPrefix(enclosure.Type, "video/") }

// parseDate returns zero if there's no usable date.
func parseDate(item *gofeed.Item) time.Time {
	if item.PublishedParsed != nil {
		return item.PublishedParsed.UTC().Truncate(time.Second)
	}
	// Weekdays aren't needed, but they're often in another language or shortened to
	// something unusual, like "Tues".
	_, date, found := strings.Cut(item.Published, ",")
	if !found {
		date = item.Published
	}
	date = strings.Replace(strings.TrimSpace(date), " Sept ", " Sep ", 1)
	for _, layout := range []string{"2 Jan 2006 15:04:05 -0700", "2 Jan 2006 15:04:05 GMT"} {
		if parsed, err := time.Parse(layout, date); err == nil {
			return parsed.UTC()
		}
	}
	return time.Time{}
}

// Durations are either plain seconds or [HH:]MM:SS. Returns 0 if unknown.
func parseDuration(input string) int {
	parts := strings.Split(strings.TrimSpace(input), ":")
	if len(parts) > 3 {
		return 0
	}
	total := 0
	for _, part := range parts {
		whole, _, _ := strings.Cut(part, ".")
		n, err := strconv.Atoi(whole)
		if err != nil || n < 0 || n > 1_000_000 {
			return 0
		}
		total = total*60 + n
	}
	return total
}

// PlainText is for titles and names, which are shown as is.
func PlainText(input string) string {
	text := textPolicy.Sanitize(input)
	// The policy escapes text for HTML.
	return strings.TrimSpace(strings.NewReplacer("&#39;", "'", "&#34;", `"`, "&lt;", "<", "&gt;", ">", "&amp;", "&").Replace(text))
}

// HTTPURL returns an empty string for anything that isn't a web address.
func HTTPURL(input string) string {
	u, err := url.Parse(strings.TrimSpace(input))
	if err != nil || u.Host == "" || (u.Scheme != "http" && u.Scheme != "https") {
		return ""
	}
	return u.String()
}

func longest(a, b string) string {
	if len(b) > len(a) {
		return b
	}
	return a
}
