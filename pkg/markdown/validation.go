package markdown

import (
	"fmt"
	"html"
	"net/url"
	"strings"
	"unicode"

	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/text"
	"github.com/yuin/goldmark/util"
)

func Validate(value string) error {
	source := []byte(value)
	document := goldmark.New().Parser().Parse(text.NewReader(source))

	return ast.Walk(document, func(node ast.Node, entering bool) (ast.WalkStatus, error) {
		if !entering {
			return ast.WalkContinue, nil
		}

		switch n := node.(type) {
		case *ast.Document, *ast.Paragraph, *ast.TextBlock, *ast.Text, *ast.String,
			*ast.List, *ast.ListItem, *ast.Emphasis:
			return ast.WalkContinue, nil

		case *ast.Link:
			err := validateLink(n.Destination)
			if err != nil {
				return ast.WalkStop, err
			}

		case *ast.LinkReferenceDefinition:
			err := validateLink(n.Destination)
			if err != nil {
				return ast.WalkStop, err
			}

		case *ast.AutoLink:
			err := validateLink(n.URL(source))
			if err != nil {
				return ast.WalkStop, err
			}

		default:
			return ast.WalkStop, fmt.Errorf("only paragraphs, lists, emphasis and HTTP/HTTPS links are allowed")
		}

		return ast.WalkContinue, nil
	})
}

func validateLink(destination []byte) error {
	unescaped := util.UnescapePunctuations(destination)
	value := html.UnescapeString(string(unescaped))

	for _, r := range value {
		if r == '\\' || unicode.IsControl(r) || unicode.IsSpace(r) {
			return fmt.Errorf("link must be an absolute HTTP/HTTPS URL without whitespace or credentials")
		}
	}

	parsedURL, err := url.Parse(value)
	if err != nil {
		return fmt.Errorf("link must be an absolute HTTP/HTTPS URL without whitespace or credentials")
	}

	if parsedURL.Hostname() == "" {
		return fmt.Errorf("link must be an absolute HTTP/HTTPS URL without whitespace or credentials")
	}

	if parsedURL.User != nil {
		return fmt.Errorf("link must be an absolute HTTP/HTTPS URL without whitespace or credentials")
	}

	scheme := strings.ToLower(parsedURL.Scheme)
	if scheme != "http" && scheme != "https" {
		return fmt.Errorf("link must be an absolute HTTP/HTTPS URL without whitespace or credentials")
	}

	return nil
}
