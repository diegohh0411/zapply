package edgeworker

import (
	"strings"
	"unicode/utf8"

	htmltomarkdown "github.com/JohannesKaufmann/html-to-markdown/v2"
	"golang.org/x/net/html"
)

// Result sizes stay under the API's limits (1 MiB markdown, 4 MiB HTML).
const (
	maxMarkdown = 900 << 10
	maxHTML     = 3500 << 10
	// maxStructured bounds the JSON-LD slimHTML keeps: a posting's
	// structured data is a few kilobytes.
	maxStructured = 512 << 10
)

// slimHTML reduces a page to its JSON-LD script blocks, which are all the
// API reads fields from (see posting's findJobPosting): a posting page is
// mostly navigation and scripts the server throws away, and sending it all
// makes the result post compete with the reader's patience. A page with no
// JSON-LD goes back truncated, as before.
func slimHTML(page string) string {
	if ld := structuredData(page); ld != "" {
		return ld
	}
	return truncate(page, maxHTML)
}

func structuredData(page string) string {
	z := html.NewTokenizer(strings.NewReader(page))
	var sb strings.Builder
	inLD := false
	for {
		switch z.Next() {
		case html.ErrorToken:
			return truncate(sb.String(), maxStructured)
		case html.StartTagToken:
			name, hasAttr := z.TagName()
			inLD = false
			if string(name) != "script" {
				continue
			}
			for hasAttr {
				var k, v []byte
				k, v, hasAttr = z.TagAttr()
				if string(k) == "type" && strings.EqualFold(strings.TrimSpace(string(v)), "application/ld+json") {
					inLD = true
				}
			}
		case html.TextToken:
			if !inLD {
				continue
			}
			inLD = false
			sb.WriteString(`<script type="application/ld+json">`)
			sb.Write(z.Text())
			sb.WriteString("</script>")
		case html.EndTagToken:
			inLD = false
		}
	}
}

// toMarkdown converts a page to markdown, without its scripts, styles and
// other non-content elements.
func toMarkdown(page string) string {
	doc, err := html.Parse(strings.NewReader(page))
	if err != nil {
		return ""
	}
	return nodeMarkdown(doc)
}

// markdownOfClass converts only the first element carrying class, or returns
// "" when the page has none.
func markdownOfClass(page, class string) string {
	doc, err := html.Parse(strings.NewReader(page))
	if err != nil {
		return ""
	}
	n := findClass(doc, class)
	if n == nil {
		return ""
	}
	return nodeMarkdown(n)
}

func nodeMarkdown(n *html.Node) string {
	prune(n)
	var sb strings.Builder
	if n.Type == html.DocumentNode {
		if err := html.Render(&sb, n); err != nil {
			return ""
		}
	} else {
		for c := n.FirstChild; c != nil; c = c.NextSibling {
			if err := html.Render(&sb, c); err != nil {
				return ""
			}
		}
	}
	md, err := htmltomarkdown.ConvertString(sb.String())
	if err != nil {
		return ""
	}
	return truncate(strings.TrimSpace(md), maxMarkdown)
}

func prune(n *html.Node) {
	for c := n.FirstChild; c != nil; {
		next := c.NextSibling
		if c.Type == html.ElementNode {
			switch c.Data {
			case "script", "style", "noscript", "svg", "iframe", "template", "link", "head":
				n.RemoveChild(c)
				c = next
				continue
			}
		}
		prune(c)
		c = next
	}
}

// metadata reads the page's title and Open Graph tags under the names the
// API's scrapers use (ogTitle, ogDescription, ...).
func metadata(page string) map[string]any {
	doc, err := html.Parse(strings.NewReader(page))
	if err != nil {
		return nil
	}
	m := map[string]any{}
	names := map[string]string{"og:title": "ogTitle", "og:description": "ogDescription", "og:site_name": "ogSiteName", "og:url": "ogUrl", "og:image": "ogImage"}
	var walk func(*html.Node)
	walk = func(n *html.Node) {
		if n.Type == html.ElementNode {
			switch n.Data {
			case "title":
				if _, ok := m["title"]; !ok && n.FirstChild != nil {
					m["title"] = truncate(strings.TrimSpace(html.UnescapeString(n.FirstChild.Data)), 500)
				}
			case "meta":
				key := attr(n, "property")
				if key == "" {
					key = attr(n, "name")
				}
				if to, ok := names[strings.ToLower(key)]; ok {
					// Some sites (LinkedIn) escape these twice: "&amp;amp;".
					if v := strings.TrimSpace(html.UnescapeString(attr(n, "content"))); v != "" {
						if _, set := m[to]; !set {
							m[to] = truncate(v, 2000)
						}
					}
				}
			}
		}
		for c := n.FirstChild; c != nil; c = c.NextSibling {
			walk(c)
		}
	}
	walk(doc)
	return m
}

func attr(n *html.Node, key string) string {
	for _, a := range n.Attr {
		if a.Key == key {
			return a.Val
		}
	}
	return ""
}

// textOfClass returns the text of the first element carrying class.
func textOfClass(page, class string) string {
	doc, err := html.Parse(strings.NewReader(page))
	if err != nil {
		return ""
	}
	found := findClass(doc, class)
	if found == nil {
		return ""
	}
	var sb strings.Builder
	var text func(*html.Node)
	text = func(n *html.Node) {
		if n.Type == html.TextNode {
			sb.WriteString(n.Data)
		}
		for c := n.FirstChild; c != nil; c = c.NextSibling {
			text(c)
		}
	}
	text(found)
	return strings.Join(strings.Fields(sb.String()), " ")
}

// findClass returns the first element under n carrying class.
func findClass(n *html.Node, class string) *html.Node {
	if n.Type == html.ElementNode {
		for _, c := range strings.Fields(attr(n, "class")) {
			if c == class {
				return n
			}
		}
	}
	for c := n.FirstChild; c != nil; c = c.NextSibling {
		if f := findClass(c, class); f != nil {
			return f
		}
	}
	return nil
}

func truncate(s string, n int) string {
	if len(s) <= n {
		return s
	}
	for n > 0 && !utf8.RuneStart(s[n]) {
		n--
	}
	return s[:n]
}
