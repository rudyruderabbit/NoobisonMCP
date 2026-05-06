package docs

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// --- search_ue_web tool ---

type SearchUEWebInput struct {
	Query string `json:"query" jsonschema:"The search query to look up (e.g. 'PCG spawn actor node')"`
}

type WebSearchResult struct {
	Title   string `json:"title"`
	URL     string `json:"url"`
	Snippet string `json:"snippet"`
}

type SearchUEWebOutput struct {
	Results []WebSearchResult `json:"results"`
}

// --- fetch_url_text tool ---

type FetchURLTextInput struct {
	URL string `json:"url" jsonschema:"The full URL to fetch the text from"`
}

type FetchURLTextOutput struct {
	Text string `json:"text"`
}

// RegisterWebSearch adds the web search tools to the MCP server.
func RegisterWebSearch(server *mcp.Server) {
	mcp.AddTool(server, &mcp.Tool{
		Name: "search_ue_web",
		Description: "Perform a live internet search for Unreal Engine documentation and forum posts. " +
			"Use this when you need up-to-date information on UE 5.7 features or Blueprints that " +
			"might not be in your training data.",
	}, SearchUEWeb)

	mcp.AddTool(server, &mcp.Tool{
		Name: "fetch_url_text",
		Description: "Fetch and extract the readable text from a given web URL. " +
			"Use this to read the full content of a documentation page found via search_ue_web.",
	}, FetchURLText)
}

func SearchUEWeb(ctx context.Context, req *mcp.CallToolRequest, input SearchUEWebInput) (*mcp.CallToolResult, SearchUEWebOutput, error) {
	if input.Query == "" {
		return nil, SearchUEWebOutput{}, fmt.Errorf("query is required")
	}

	// Format query specifically for UE 5.7 Epic Games docs and forums
	fullQuery := fmt.Sprintf("site:dev.epicgames.com OR site:forums.unrealengine.com Unreal Engine 5.7 %s", input.Query)
	searchURL := fmt.Sprintf("https://html.duckduckgo.com/html/?q=%s", url.QueryEscape(fullQuery))

	httpReq, err := http.NewRequestWithContext(ctx, "GET", searchURL, nil)
	if err != nil {
		return nil, SearchUEWebOutput{}, err
	}
	
	// DDG requires a User-Agent
	httpReq.Header.Set("User-Agent", "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/91.0.4472.124 Safari/537.36")

	client := &http.Client{Timeout: 10 * time.Second}
	resp, err := client.Do(httpReq)
	if err != nil {
		return nil, SearchUEWebOutput{}, fmt.Errorf("search failed: %w", err)
	}
	defer resp.Body.Close()

	bodyBytes, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, SearchUEWebOutput{}, err
	}
	html := string(bodyBytes)

	// Very simple regex parsing for DDG HTML results
	// This is brittle but works without external dependencies like goquery
	resultBlockRegex := regexp.MustCompile(`(?s)<div class="result__body">.*?</div>\s*</div>`)
	titleRegex := regexp.MustCompile(`(?s)<h2 class="result__title">.*?<a[^>]*>(.*?)</a>`)
	urlRegex := regexp.MustCompile(`(?s)<a class="result__url" href="([^"]+)"`)
	snippetRegex := regexp.MustCompile(`(?s)<a class="result__snippet[^>]*>(.*?)</a>`)
	tagRegex := regexp.MustCompile(`<[^>]*>`)

	var results []WebSearchResult
	blocks := resultBlockRegex.FindAllString(html, 5) // Get top 5

	for _, block := range blocks {
		titleMatch := titleRegex.FindStringSubmatch(block)
		urlMatch := urlRegex.FindStringSubmatch(block)
		snippetMatch := snippetRegex.FindStringSubmatch(block)

		if len(titleMatch) > 1 && len(urlMatch) > 1 {
			title := tagRegex.ReplaceAllString(titleMatch[1], "")
			title = strings.TrimSpace(htmlUnescape(title))
			
			link := urlMatch[1]
			if strings.HasPrefix(link, "//") {
				link = "https:" + link
			}

			snippet := ""
			if len(snippetMatch) > 1 {
				snippet = tagRegex.ReplaceAllString(snippetMatch[1], "")
				snippet = strings.TrimSpace(htmlUnescape(snippet))
			}

			results = append(results, WebSearchResult{
				Title:   title,
				URL:     link,
				Snippet: snippet,
			})
		}
	}

	return nil, SearchUEWebOutput{Results: results}, nil
}

func FetchURLText(ctx context.Context, req *mcp.CallToolRequest, input FetchURLTextInput) (*mcp.CallToolResult, FetchURLTextOutput, error) {
	if input.URL == "" {
		return nil, FetchURLTextOutput{}, fmt.Errorf("url is required")
	}

	httpReq, err := http.NewRequestWithContext(ctx, "GET", input.URL, nil)
	if err != nil {
		return nil, FetchURLTextOutput{}, err
	}
	
	httpReq.Header.Set("User-Agent", "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36")

	client := &http.Client{Timeout: 10 * time.Second}
	resp, err := client.Do(httpReq)
	if err != nil {
		return nil, FetchURLTextOutput{}, fmt.Errorf("fetch failed: %w", err)
	}
	defer resp.Body.Close()

	bodyBytes, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, FetchURLTextOutput{}, err
	}
	html := string(bodyBytes)

	// Extract body
	bodyRegex := regexp.MustCompile(`(?is)<body[^>]*>(.*?)</body>`)
	bodyMatch := bodyRegex.FindStringSubmatch(html)
	content := html
	if len(bodyMatch) > 1 {
		content = bodyMatch[1]
	}

	// Strip script and style tags completely
	scriptRegex := regexp.MustCompile(`(?is)<script[^>]*>.*?</script>`)
	styleRegex := regexp.MustCompile(`(?is)<style[^>]*>.*?</style>`)
	content = scriptRegex.ReplaceAllString(content, " ")
	content = styleRegex.ReplaceAllString(content, " ")

	// Strip all HTML tags
	tagRegex := regexp.MustCompile(`<[^>]*>`)
	content = tagRegex.ReplaceAllString(content, " ")

	// Condense whitespace
	wsRegex := regexp.MustCompile(`\s+`)
	content = wsRegex.ReplaceAllString(content, " ")
	content = strings.TrimSpace(htmlUnescape(content))

	// Truncate if too long (approx 20,000 chars)
	if len(content) > 20000 {
		content = content[:20000] + "\n...[Truncated]"
	}

	return nil, FetchURLTextOutput{Text: content}, nil
}

// Simple HTML unescape for common entities
func htmlUnescape(s string) string {
	s = strings.ReplaceAll(s, "&quot;", "\"")
	s = strings.ReplaceAll(s, "&apos;", "'")
	s = strings.ReplaceAll(s, "&amp;", "&")
	s = strings.ReplaceAll(s, "&lt;", "<")
	s = strings.ReplaceAll(s, "&gt;", ">")
	s = strings.ReplaceAll(s, "&#x27;", "'")
	s = strings.ReplaceAll(s, "&#39;", "'")
	return s
}
