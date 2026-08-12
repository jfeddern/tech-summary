// ABOUTME: Configuration management for tech news sources
// ABOUTME: Handles parsing and validation of config.yaml files

package config

import (
	"fmt"
	"os"
	"regexp"

	"gopkg.in/yaml.v3"
)

type SourceType string

const (
	GitHubReleases SourceType = "github_releases"
	RSSFeed        SourceType = "rss_feed"
	AtomFeed       SourceType = "atom_feed"
	WebPage        SourceType = "web_page"
)

type Source struct {
	Name     string     `yaml:"name"`
	Type     SourceType `yaml:"type"`
	URL      string     `yaml:"url"`
	Selector string     `yaml:"selector,omitempty"` // CSS selector for web scraping
	Include  []string   `yaml:"include,omitempty"`  // keep only items matching one of these patterns
	Exclude  []string   `yaml:"exclude,omitempty"`  // drop items matching any of these patterns
}

type Config struct {
	Sources []Source `yaml:"sources"`
}

func Load(filePath string) (*Config, error) {
	data, err := os.ReadFile(filePath)
	if err != nil {
		return nil, fmt.Errorf("failed to read config file: %w", err)
	}

	var config Config
	if err := yaml.Unmarshal(data, &config); err != nil {
		return nil, fmt.Errorf("failed to parse config file: %w", err)
	}

	if err := config.Validate(); err != nil {
		return nil, fmt.Errorf("invalid configuration: %w", err)
	}

	return &config, nil
}

// FindSource returns the source configured under the given name.
func (c *Config) FindSource(name string) (Source, bool) {
	for _, source := range c.Sources {
		if source.Name == name {
			return source, true
		}
	}

	return Source{}, false
}

// SourceNames lists the configured source names in the order they appear.
func (c *Config) SourceNames() []string {
	names := make([]string, 0, len(c.Sources))
	for _, source := range c.Sources {
		names = append(names, source.Name)
	}

	return names
}

func (c *Config) Validate() error {
	if len(c.Sources) == 0 {
		return fmt.Errorf("no sources configured")
	}

	for i, source := range c.Sources {
		if source.Name == "" {
			return fmt.Errorf("source at index %d is missing name", i)
		}
		if source.URL == "" {
			return fmt.Errorf("source '%s' is missing URL", source.Name)
		}
		if !isValidSourceType(source.Type) {
			return fmt.Errorf("source '%s' has invalid type: %s", source.Name, source.Type)
		}
		if _, err := CompilePatterns(source.Include); err != nil {
			return fmt.Errorf("source '%s' has an invalid include pattern: %w", source.Name, err)
		}
		if _, err := CompilePatterns(source.Exclude); err != nil {
			return fmt.Errorf("source '%s' has an invalid exclude pattern: %w", source.Name, err)
		}
	}

	return nil
}

// CompilePatterns turns keyword patterns into regular expressions. Matching is
// case-insensitive, so a plain word like "eks" matches however the source
// capitalises it.
func CompilePatterns(patterns []string) ([]*regexp.Regexp, error) {
	var compiled []*regexp.Regexp

	for _, pattern := range patterns {
		expression, err := regexp.Compile("(?i)" + pattern)
		if err != nil {
			return nil, fmt.Errorf("%q: %w", pattern, err)
		}
		compiled = append(compiled, expression)
	}

	return compiled, nil
}

func isValidSourceType(sourceType SourceType) bool {
	switch sourceType {
	case GitHubReleases, RSSFeed, AtomFeed, WebPage:
		return true
	default:
		return false
	}
}
