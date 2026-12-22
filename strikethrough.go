package cjkfriendly

import (
	"github.com/tats-u/goldmark-cjk-friendly/v3/internal"
	"github.com/yuin/goldmark/v2/ast"
	east "github.com/yuin/goldmark/v2/extension/ast"
	"github.com/yuin/goldmark/v2/parser"
	"github.com/yuin/goldmark/v2/text"
)

// NewStrikethroughParser enables CJK-friendly single and double tilde strikethrough.
// For HTML output, use extension.NewStrikethroughHTMLRenderer.
func NewStrikethroughParser() parser.Extension {
	return &inlineExtension{&strikethroughParser{}}
}

// Goldmark v2.2.1's strikethrough parser calls parser.ParseDelimiter directly,
// even when configured with extension.WithParseDelimiterFunc.
type strikethroughParser struct{}

func (*strikethroughParser) Trigger() []byte { return []byte{'~'} }

func (s *strikethroughParser) Parse(_ ast.Node, block text.Reader, pc parser.Context) ast.Node {
	line, _ := block.PeekLine()
	if block.PrecedingCharacter() == '~' || (len(line) >= 3 && line[1] == '~' && line[2] == '~') {
		return nil
	}
	return internal.ParseDelimiter(block, 1, s, pc)
}

func (*strikethroughParser) IsDelimiter(b byte) bool { return b == '~' }

func (*strikethroughParser) CanOpenCloser(opener, closer *parser.Delimiter) bool {
	return opener.Char == closer.Char
}

func (*strikethroughParser) OnMatch(int) ast.Node { return east.NewStrikethrough() }
