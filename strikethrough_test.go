package cjkfriendly_test

import (
	"testing"

	. "github.com/tats-u/goldmark-cjk-friendly/v3"
	"github.com/yuin/goldmark/v2/extension"
	"github.com/yuin/goldmark/v2/parser"
	"github.com/yuin/goldmark/v2/renderer/html"
	"github.com/yuin/goldmark/v2/testutil"
)

func TestStrikethrough(t *testing.T) {
	markdown := testutil.NewMarkdownToStringFunc(
		parser.New(parser.WithExtensions(NewStrikethroughParser())),
		html.New(html.WithUnsafe(), html.WithExtensions(extension.NewStrikethroughHTMLRenderer())),
	)
	testutil.DoTestCaseFile(markdown, "_test/strikethrough.txt", t, testutil.ParseCliCaseArg()...)
}
