package cjkfriendly_test

import (
	"testing"

	. "github.com/tats-u/goldmark-cjk-friendly/v3"
	"github.com/yuin/goldmark/v2/ast"
	"github.com/yuin/goldmark/v2/extension"
	east "github.com/yuin/goldmark/v2/extension/ast"
	"github.com/yuin/goldmark/v2/parser"
	"github.com/yuin/goldmark/v2/renderer/html"
	"github.com/yuin/goldmark/v2/testutil"
)

func TestCJKFriendlyEmphasisWithGFM(t *testing.T) {
	markdown := testutil.NewMarkdownToStringFunc(
		parser.New(parser.WithExtensions(NewEmphasisParser(), NewStrikethroughParser())),
		html.New(html.WithXHTML(), html.WithUnsafe(), html.WithExtensions(extension.NewStrikethroughHTMLRenderer())),
	)
	no := 1
	testutil.DoTestCase(
		markdown,
		testutil.MarkdownTestCase{
			No:          no,
			Description: "Only preceding character of the opening mark is a normal CJK character",
			Markdown:    "この~~`wrong code`もとい~~**`correct code`**を太字化",
			Expected:    "<p>この<del><code>wrong code</code>もとい</del><strong><code>correct code</code></strong>を太字化</p>",
		},
		t,
	)
}

func TestCJKFriendlyEmphasisWithEscapedSpaceAndGFM(t *testing.T) {
	markdown := testutil.NewMarkdownToStringFunc(
		parser.New(parser.WithEscapedSpace(), parser.WithExtensions(NewEmphasisParser(), NewStrikethroughParser())),
		html.New(html.WithXHTML(), html.WithUnsafe(), html.WithExtensions(extension.NewStrikethroughHTMLRenderer())),
	)
	no := 1
	testutil.DoTestCase(
		markdown,
		testutil.MarkdownTestCase{
			No:          no,
			Description: "Recognizes the following supplementary han character",
			Markdown:    "a\\ **()**\\ a𩸽**()**𩸽𠮷~~()~~𠮷",
			Expected:    "<p>a<strong>()</strong>a𩸽<strong>()</strong>𩸽𠮷<del>()</del>𠮷</p>",
		},
		t,
	)
}

func TestGFMIntegration(t *testing.T) {
	p := parser.New(parser.WithExtensions(extension.NewGFMParser(), NewEmphasisParser(), NewStrikethroughParser()))
	markdown := testutil.NewMarkdownToStringFunc(p, html.New(html.WithExtensions(extension.NewGFMHTMLRenderer())))
	testutil.DoTestCase(markdown, testutil.MarkdownTestCase{
		No:       1,
		Markdown: "あ~~**()**~~い~~()~~う",
		Expected: "<p>あ<del><strong>()</strong></del>い<del>()</del>う</p>",
	}, t)
}

func TestDelimiterPositions(t *testing.T) {
	p := parser.New(parser.WithExtensions(NewEmphasisParser(), NewStrikethroughParser()))
	doc := p.Parse([]byte("あ*()*い**()**う~~()~~え"))
	node := doc.FirstChild().FirstChild()
	for _, want := range []struct {
		kind   ast.NodeKind
		prefix string
	}{
		{ast.KindEmphasis, "あ"},
		{ast.KindStrong, "あ*()*い"},
		{east.KindStrikethrough, "あ*()*い**()**う"},
	} {
		for node != nil && node.Kind() == ast.KindText {
			node = node.NextSibling()
		}
		if node == nil || node.Kind() != want.kind {
			t.Fatalf("expected %s after %q, got %T", want.kind, want.prefix, node)
		}
		if node.Pos() != len(want.prefix) {
			t.Errorf("%s position = %d, want %d", want.kind, node.Pos(), len(want.prefix))
		}
		node = node.NextSibling()
	}
}
