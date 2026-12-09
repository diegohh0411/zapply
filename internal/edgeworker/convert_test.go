package edgeworker

import "testing"

func TestMetadataUnescapesTwiceEscapedTags(t *testing.T) {
	m := metadata(`<html><head><title>Cloud &amp;amp; Infra</title><meta property="og:title" content="Cloud &amp;amp; Infra"></head></html>`)
	if m["title"] != "Cloud & Infra" || m["ogTitle"] != "Cloud & Infra" {
		t.Errorf("metadata = %v", m)
	}
}

func TestSlimHTMLKeepsOnlyJSONLD(t *testing.T) {
	page := `<html><head><title>Nav</title><script src="app.js"></script>` +
		`<script type="application/ld+json">{"@type":"JobPosting","title":"Engineer"}</script></head>` +
		`<body>navigation<script>track()</script></body></html>`
	got := slimHTML(page)
	if got != `<script type="application/ld+json">{"@type":"JobPosting","title":"Engineer"}</script>` {
		t.Errorf("slimHTML = %q", got)
	}
	// Without JSON-LD the page goes back as it was (truncated at most).
	if got := slimHTML("<p>no structured data</p>"); got != "<p>no structured data</p>" {
		t.Errorf("slimHTML without JSON-LD = %q", got)
	}
}

func TestMarkdownOfClassMissing(t *testing.T) {
	if md := markdownOfClass(`<p>x</p>`, "show-more-less-html__markup"); md != "" {
		t.Errorf("markdown = %q", md)
	}
}
