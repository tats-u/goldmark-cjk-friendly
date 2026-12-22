// Package cjkfriendly extends Goldmark's emphasis and strikethrough rules for CJK text.
package cjkfriendly

import (
	"github.com/yuin/goldmark/v2/parser"
	"github.com/yuin/goldmark/v2/util"
)

type inlineExtension struct {
	inline parser.InlineParser
}

func (e *inlineExtension) ParserOptions(*parser.Config) []parser.Option {
	// Run before Goldmark's CommonMark and GFM parsers at priority 500.
	return []parser.Option{parser.WithInlineParsers(util.Prioritized(e.inline, 499))}
}
