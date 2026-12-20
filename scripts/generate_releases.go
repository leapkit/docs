package main

import (
	"cmp"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"regexp"
	"slices"
	"strings"
	"time"
)

type repoSource struct {
	label string
	repo  string
}

var repos = []repoSource{
	{label: "core", repo: "leapkit/core"},
	{label: "tools", repo: "leapkit/tools"},
}

type githubRelease struct {
	TagName     string `json:"tag_name"`
	HTMLURL     string `json:"html_url"`
	Body        string `json:"body"`
	Draft       bool   `json:"draft"`
	PublishedAt string `json:"published_at"`
	CreatedAt   string `json:"created_at"`
	label       string
}

func (r githubRelease) dateStamp() string {
	return cmp.Or(r.PublishedAt, r.CreatedAt)
}

var headingRE = regexp.MustCompile(`^(#{1,4})\s+(.*)$`)

func main() {
	client := &http.Client{Timeout: 20 * time.Second}
	token := cmp.Or(os.Getenv("GITHUB_TOKEN"), os.Getenv("GH_TOKEN"))

	var entries []githubRelease
	for _, src := range repos {
		releases, err := fetchReleases(client, src.repo, token)
		if err != nil {
			fmt.Fprintf(os.Stderr, "fetch %s releases: %v\n", src.repo, err)
			os.Exit(1)
		}
		for _, rel := range releases {
			if rel.Draft {
				continue
			}
			rel.label = src.label
			entries = append(entries, rel)
		}
	}

	slices.SortFunc(entries, func(a, b githubRelease) int {
		return strings.Compare(b.dateStamp(), a.dateStamp())
	})

	if err := os.WriteFile("releases.md", []byte(buildMarkdown(entries)), 0o644); err != nil {
		fmt.Fprintf(os.Stderr, "write releases.md: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("Wrote %d releases to releases.md\n", len(entries))
}

func fetchReleases(client *http.Client, repo, token string) ([]githubRelease, error) {
	url := fmt.Sprintf("https://api.github.com/repos/%s/releases?per_page=100", repo)
	req, err := http.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("User-Agent", "leapkit-docs-release-generator")
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}

	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("unexpected status %s", resp.Status)
	}

	var releases []githubRelease
	if err := json.NewDecoder(resp.Body).Decode(&releases); err != nil {
		return nil, err
	}
	return releases, nil
}

func shiftHeadings(body string) string {
	body = strings.ReplaceAll(body, "\r\n", "\n")
	lines := strings.Split(body, "\n")
	out := make([]string, 0, len(lines))
	inFence := false

	for _, line := range lines {
		trimmed := strings.TrimLeft(line, " \t")
		if strings.HasPrefix(trimmed, "```") || strings.HasPrefix(trimmed, "~~~") {
			inFence = !inFence
			out = append(out, line)
			continue
		}

		if !inFence {
			if match := headingRE.FindStringSubmatch(line); match != nil {
				level := min(len(match[1])+2, 6)
				out = append(out, strings.Repeat("#", level)+" "+match[2])
				continue
			}
		}

		out = append(out, line)
	}

	return strings.TrimSpace(strings.Join(out, "\n"))
}

func buildMarkdown(entries []githubRelease) string {
	var b strings.Builder
	b.WriteString("---\n")
	b.WriteString("title: \"Releases\"\n")
	b.WriteString("index: 3\n")
	b.WriteString("---\n\n")
	b.WriteString("A chronological feed of releases across [**leapkit/core**](https://github.com/leapkit/core/releases) and [**leapkit/tools**](https://github.com/leapkit/tools/releases).\n\n")

	for _, entry := range entries {
		date := entry.dateStamp()
		if len(date) >= 10 {
			date = date[:10]
		}

		fmt.Fprintf(&b, "## `%s` %s — %s\n\n", entry.label, entry.TagName, date)
		fmt.Fprintf(&b, "[View release on GitHub](%s)\n\n", entry.HTMLURL)

		if body := shiftHeadings(entry.Body); body != "" {
			b.WriteString(body)
			b.WriteString("\n\n")
		}
		b.WriteString("---\n\n")
	}

	return strings.TrimRight(b.String(), "\n") + "\n"
}
