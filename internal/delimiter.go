package internal

import (
	"unicode/utf8"

	"github.com/yuin/goldmark/v2/ast"
	"github.com/yuin/goldmark/v2/parser"
	"github.com/yuin/goldmark/v2/text"
	"github.com/yuin/goldmark/v2/util"
)

// ParseDelimiter implements parser.ParseDelimiterFunc with CJK flanking rules.
func ParseDelimiter(block text.Reader, minimum int, processor parser.DelimiterProcessor, pc parser.Context) ast.Node {
	line, segment := block.PeekLine()
	if len(line) == 0 || !processor.IsDelimiter(line[0]) {
		return nil
	}
	c := line[0]
	n := 1
	for n < len(line) && line[n] == c {
		n++
	}
	if n < minimum {
		return nil
	}
	before := block.PrecedingCharacter()
	after := rune(' ')
	if n < len(line) {
		after = util.ToRune(line, n)
	}

	// A variation selector can change how the preceding punctuation is classified.
	beforeIsWhitespace := util.IsSpaceRune(before)
	beforeIsCJK := IsIdeographicVS(before)
	if IsNonEmojiGeneralPurposeVS(before) {
		if base, ok := PrecedingToRune(block.Source(), segment.Start-utf8.RuneLen(before)); ok {
			beforeIsCJK = IsCJKAmbiguousPunctuation(base, before)
			before = base
		}
	}
	beforeIsCJK = beforeIsCJK || IsCJK(before)
	afterIsCJK := IsCJK(after)
	beforeIsPunctuation := util.IsPunctRune(before)
	afterIsPunctuation := util.IsPunctRune(after)
	afterIsWhitespace := util.IsSpaceRune(after)

	left := !afterIsWhitespace &&
		(!afterIsPunctuation || afterIsCJK || beforeIsWhitespace || beforeIsCJK || beforeIsPunctuation)
	right := !beforeIsWhitespace &&
		(!beforeIsPunctuation || beforeIsCJK || afterIsWhitespace || afterIsCJK || afterIsPunctuation)
	canOpen, canClose := left, right
	if c == '_' {
		canOpen = left && (!right || beforeIsPunctuation)
		canClose = right && (!left || afterIsPunctuation)
	}
	node := parser.NewDelimiter(canOpen, canClose, n, c, processor)
	node.Value = text.NewSingleLineValueFromSegment(segment.WithStop(segment.Start+n), block.Decoder())
	block.Advance(n)
	pc.PushDelimiter(node)
	return node
}
