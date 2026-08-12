// ABOUTME: Keyword filtering of fetched items against a source's patterns
// ABOUTME: Keeps items matching any include pattern and drops any exclude match

package crawler

import (
	"regexp"

	"github.com/jfeddern/tech-summary/pkg/config"
)

type itemFilter struct {
	include []*regexp.Regexp
	exclude []*regexp.Regexp
}

func newItemFilter(source config.Source) (*itemFilter, error) {
	include, err := config.CompilePatterns(source.Include)
	if err != nil {
		return nil, err
	}

	exclude, err := config.CompilePatterns(source.Exclude)
	if err != nil {
		return nil, err
	}

	return &itemFilter{include: include, exclude: exclude}, nil
}

// keep reports whether an item survives filtering. An item must match at least
// one include pattern, unless none are configured, and must match no exclude
// pattern. Excludes win, so a narrow exclusion can carve into a broad include.
func (f *itemFilter) keep(item Item) bool {
	for _, expression := range f.exclude {
		if matchesItem(expression, item) {
			return false
		}
	}

	if len(f.include) == 0 {
		return true
	}

	for _, expression := range f.include {
		if matchesItem(expression, item) {
			return true
		}
	}

	return false
}

func matchesItem(expression *regexp.Regexp, item Item) bool {
	return expression.MatchString(item.Title) || expression.MatchString(item.Summary)
}
