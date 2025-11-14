package utils

import (
	"linkmefu/internal/model"
	"net/http"
	"time"

	"golang.org/x/net/html"
)

func GetLinkPreview(url string) (*model.LinkPreview, error) {
	client := &http.Client{
		Timeout: 5 * time.Second,
	}

	resp, err := client.Get(url)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	// Парсим HTML для извлечения Open Graph метаданных
	doc, err := html.Parse(resp.Body)
	if err != nil {
		return nil, err
	}

	preview := &model.LinkPreview{URL: url}
	extractMetaTags(doc, preview)

	// Если не нашли OG теги, используем title как заголовок
	if preview.Title == "" {
		preview.Title = extractTitle(doc)
	}

	return preview, nil
}

func extractMetaTags(n *html.Node, preview *model.LinkPreview) {
	if n.Type == html.ElementNode && n.Data == "meta" {
		var property, content string
		for _, attr := range n.Attr {
			switch attr.Key {
			case "property", "name":
				property = attr.Val
			case "content":
				content = attr.Val
			}
		}

		switch property {
		case "og:title":
			preview.Title = content
		case "og:description":
			preview.Description = content
		case "og:image":
			preview.Image = content
		case "description":
			if preview.Description == "" {
				preview.Description = content
			}
		}
	}

	for c := n.FirstChild; c != nil; c = c.NextSibling {
		extractMetaTags(c, preview)
	}
}

func extractTitle(n *html.Node) string {
	if n.Type == html.ElementNode && n.Data == "title" {
		if n.FirstChild != nil {
			return n.FirstChild.Data
		}
	}

	for c := n.FirstChild; c != nil; c = c.NextSibling {
		if title := extractTitle(c); title != "" {
			return title
		}
	}

	return ""
}
