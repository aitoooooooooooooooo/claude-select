package main

import "testing"

func TestSearchExpressionMatches(t *testing.T) {
	tests := []struct {
		name    string
		query   string
		matches []string
		misses  []string
	}{
		{
			name: "empty query", query: "",
			matches: []string{"default", "deepseek-v4-pro", "北京"},
		},
		{
			name: "whitespace only", query: " \t\n\u3000 ",
			matches: []string{"default", "deepseek-v4-pro"},
		},
		{
			name: "case insensitive substring", query: "PrO",
			matches: []string{"deepseek-v4-pro", "PRO-openai", "apropos"},
			misses:  []string{"deepseek-mini", "p-r-o"},
		},
		{
			name: "space AND", query: "a b",
			matches: []string{"ab", "abc", "a-b", "a b", "b-a", "B_A"},
			misses:  []string{"alpha", "bbb", "default"},
		},
		{
			name: "multiple whitespace separators", query: "  deepseek\tpro\u3000v4  ",
			matches: []string{"deepseek-v4-pro", "PRO-v4-DEEPSEEK"},
			misses:  []string{"deepseek-v4-mini", "openai-v4-pro", "deepseek-pro"},
		},
		{
			name: "OR", query: "deepseek | openai",
			matches: []string{"deepseek-v4-pro", "openai-mini", "deepseek-openai"},
			misses:  []string{"default", "local-mini"},
		},
		{
			name: "OR without surrounding spaces", query: "deepseek|openai|local",
			matches: []string{"deepseek-mini", "openai-mini", "local-pro"},
			misses:  []string{"default"},
		},
		{
			name: "exclude a condition", query: "deepseek pro !test",
			matches: []string{"deepseek-v4-pro", "pro-deepseek"},
			misses:  []string{"deepseek-v4-pro-test", "deepseek-mini", "openai-pro"},
		},
		{
			name: "exclusion only", query: "!test !old",
			matches: []string{"default", "deepseek-pro"},
			misses:  []string{"TEST-openai", "deepseek-old", "old-test"},
		},
		{
			name: "NOT then AND then OR", query: "deepseek pro | openai !test",
			matches: []string{"deepseek-pro", "deepseek-pro-test", "openai-mini", "openai-pro"},
			misses:  []string{"deepseek-mini", "openai-mini-test", "local-pro"},
		},
		{
			name: "AND on both sides of OR", query: "deepseek pro | openai mini",
			matches: []string{"deepseek-pro", "openai-mini"},
			misses:  []string{"deepseek-mini", "openai-pro", "local-mini"},
		},
		{
			name: "literal phrase", query: `"a b"`,
			matches: []string{"a b", "prefix-A B-suffix"},
			misses:  []string{"ab", "a-b", "b-a", "a  b"},
		},
		{
			name: "literal whitespace", query: `" "`,
			matches: []string{"a b", "a  b"},
			misses:  []string{"ab", "a-b"},
		},
		{
			name: "negated phrase", query: `!"a b"`,
			matches: []string{"ab", "a-b", "b-a", "a  b"},
			misses:  []string{"a b", "prefix-a b-suffix"},
		},
		{
			name: "quoted operators", query: `"!a|b"`,
			matches: []string{"!a|b", "prefix-!a|b"},
			misses:  []string{"a", "b", "a|b"},
		},
		{
			name: "escaped pipe", query: `a\|b`,
			matches: []string{"a|b", "prefix-a|b"},
			misses:  []string{"a", "b", "a-b"},
		},
		{
			name: "escaped leading exclusion", query: `\!test`,
			matches: []string{"!test", "prefix-!test"},
			misses:  []string{"test", "default"},
		},
		{
			name: "escaped space", query: `a\ b`,
			matches: []string{"a b", "a b-pro"},
			misses:  []string{"ab", "a-b", "b-a"},
		},
		{
			name: "escaped quote in phrase", query: `"say\"hi"`,
			matches: []string{`say"hi`, `prefix-say"hi`},
			misses:  []string{"sayhi", "say-hi"},
		},
		{
			name: "escaped backslash", query: `path\\dev`,
			matches: []string{`path\dev`},
			misses:  []string{"pathdev", "path-dev"},
		},
		{
			name: "adjacent quoted segments", query: `a" b"c`,
			matches: []string{"a bc", "prefix-a bc"},
			misses:  []string{"abc", "a b c"},
		},
		{
			name: "non-prefix exclamation is literal", query: "pro!",
			matches: []string{"pro!", "openai-pro!"},
			misses:  []string{"pro", "!pro"},
		},
		{
			name: "Unicode conditions", query: "北京 ÄPI",
			matches: []string{"北京-äpi", "ÄPI-北京-pro"},
			misses:  []string{"北京-api", "上海-äpi"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			expression, err := parseSearchExpression(tt.query)
			if err != nil {
				t.Fatal(err)
			}
			for _, name := range tt.matches {
				if !expression.matches(name) {
					t.Errorf("query %q should match %q", tt.query, name)
				}
			}
			for _, name := range tt.misses {
				if expression.matches(name) {
					t.Errorf("query %q should not match %q", tt.query, name)
				}
			}
		})
	}
}

func TestSearchExpressionRejectsInvalidQueries(t *testing.T) {
	queries := []string{
		"|", "| alpha", "alpha |", "alpha |  ", "alpha || beta", "alpha | | beta",
		"!", "! test", "!!test", "a | !", `""`, `!""`, `alpha ""`,
		`"alpha`, `alpha "b`, `alpha\`, `"alpha\`,
	}
	for _, query := range queries {
		t.Run(query, func(t *testing.T) {
			if _, err := parseSearchExpression(query); err == nil {
				t.Fatalf("query %q should report an error", query)
			}
		})
	}
}
