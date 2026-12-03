package mailcoach

import (
	"context"
	"errors"
	"net/http"
	"net/url"
	"strconv"
	"strings"
)

// ListOptions selects a page, ordering and server-supported filters.
// Zero page sizes and page numbers leave the server defaults unchanged.
type ListOptions struct {
	Page    int
	PerPage int
	Sort    string
	Filters map[string]string
}

// Links are the API's navigation URLs. Empty strings represent absent links.
type Links struct {
	First string `json:"first"`
	Last  string `json:"last"`
	Prev  string `json:"prev"`
	Next  string `json:"next"`
}

// Page contains one page of resources, with unmodified server metadata.
type Page[T any] struct {
	Data   []T            `json:"data"`
	Links  Links          `json:"links"`
	Meta   map[string]any `json:"meta"`
	client *Client
	url    *url.URL
}

// Next follows the server link, or returns nil when there is no next page.
func (p *Page[T]) Next(ctx context.Context) (*Page[T], error) {
	return pageLink[T](ctx, p.client, p.Links.Next, p.url)
}

// Previous follows the server link, or returns nil when there is no previous page.
func (p *Page[T]) Previous(ctx context.Context) (*Page[T], error) {
	return pageLink[T](ctx, p.client, p.Links.Prev, p.url)
}

func pageLink[T any](ctx context.Context, c *Client, link string, current *url.URL) (*Page[T], error) {
	if link == "" {
		return nil, nil
	}
	if c == nil {
		return nil, errors.New("mailcoach: page is not attached to a client")
	}
	if current != nil && strings.HasPrefix(link, "?") {
		link = current.EscapedPath() + link
	}
	u, err := c.apiURL(link)
	if err != nil {
		return nil, err
	}
	var page Page[T]
	if err := c.Request(ctx, http.MethodGet, u.String(), nil, &page); err != nil {
		return nil, err
	}
	if page.Data == nil {
		return nil, errors.New("mailcoach: response is missing page data")
	}
	page.client = c
	page.url = u
	return &page, nil
}

func list[T any](ctx context.Context, c *Client, options ListOptions, parts ...string) (*Page[T], error) {
	path, err := resourcePath(parts...)
	if err != nil {
		return nil, err
	}
	query := url.Values{}
	if options.Page != 0 {
		query.Set("page", strconv.Itoa(options.Page))
	}
	if options.PerPage != 0 {
		query.Set("per_page", strconv.Itoa(options.PerPage))
	}
	if options.Sort != "" {
		query.Set("sort", options.Sort)
	}
	for name, value := range options.Filters {
		query.Set("filter["+name+"]", value)
	}
	if len(query) != 0 {
		path += "?" + query.Encode()
	}
	return pageLink[T](ctx, c, path, nil)
}
