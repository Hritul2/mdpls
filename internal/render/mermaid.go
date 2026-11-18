package render

import (
	"bytes"
	_ "embed"

	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/parser"
	"github.com/yuin/goldmark/renderer"
	"github.com/yuin/goldmark/text"
	"github.com/yuin/goldmark/util"
)

// MermaidJS is the vendored mermaid bundle (mermaid@11.4.1, MIT), served at
// /__mdpls/mermaid.js so diagrams render without any network request.
//
//go:embed assets/mermaid.min.js
var MermaidJS []byte

// kindMermaid marks a ```mermaid fenced block.
var kindMermaid = ast.NewNodeKind("MermaidBlock")

type mermaidBlock struct {
	ast.BaseBlock
	src []byte
}

func (n *mermaidBlock) Kind() ast.NodeKind { return kindMermaid }
func (n *mermaidBlock) IsRaw() bool        { return true }
func (n *mermaidBlock) Dump(source []byte, level int) {
	ast.DumpHelper(n, source, level, nil, nil)
}

// mermaidExt turns ```mermaid fences into <pre class="mermaid"> holding the
// escaped diagram source, instead of syntax-highlighted code. The page script
// draws them in the browser; without JS the source still shows.
type mermaidExt struct{}

func (mermaidExt) Extend(m goldmark.Markdown) {
	m.Parser().AddOptions(parser.WithASTTransformers(util.Prioritized(mermaidTransformer{}, 100)))
	m.Renderer().AddOptions(renderer.WithNodeRenderers(util.Prioritized(mermaidRenderer{}, 100)))
}

type mermaidTransformer struct{}

func (mermaidTransformer) Transform(doc *ast.Document, reader text.Reader, _ parser.Context) {
	source := reader.Source()
	var found []*ast.FencedCodeBlock
	ast.Walk(doc, func(n ast.Node, entering bool) (ast.WalkStatus, error) {
		if fcb, ok := n.(*ast.FencedCodeBlock); ok && entering && string(fcb.Language(source)) == "mermaid" {
			found = append(found, fcb)
		}
		return ast.WalkContinue, nil
	})
	// Replace after walking: swapping nodes mid-walk would derail it.
	for _, fcb := range found {
		var src bytes.Buffer
		lines := fcb.Lines()
		for i := 0; i < lines.Len(); i++ {
			seg := lines.At(i)
			src.Write(seg.Value(source))
		}
		fcb.Parent().ReplaceChild(fcb.Parent(), fcb, &mermaidBlock{src: src.Bytes()})
	}
}

type mermaidRenderer struct{}

func (mermaidRenderer) RegisterFuncs(reg renderer.NodeRendererFuncRegisterer) {
	reg.Register(kindMermaid, func(w util.BufWriter, _ []byte, n ast.Node, entering bool) (ast.WalkStatus, error) {
		if entering {
			w.WriteString(`<pre class="mermaid">`)
			w.Write(util.EscapeHTML(n.(*mermaidBlock).src))
			w.WriteString("</pre>\n")
		}
		return ast.WalkSkipChildren, nil
	})
}
