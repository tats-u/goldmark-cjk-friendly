package cjkfriendly

import (
	"github.com/tats-u/goldmark-cjk-friendly/v3/internal"
	"github.com/yuin/goldmark/v2/parser"
)

// NewEmphasisParser enables CJK-friendly emphasis and strong emphasis.
func NewEmphasisParser() parser.Extension {
	return &inlineExtension{parser.NewEmphasisParser(parser.WithParseDelimiterFunc(internal.ParseDelimiter))}
}
