package anki

import (
	"github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/renderer"
	"github.com/yuin/goldmark/util"
)

type Renderer struct{}

func NewRenderer() renderer.NodeRenderer {
	return &Renderer{}
}

func (r Renderer) AddOptions(opts ...renderer.Option) {}

func (r *Renderer) RegisterFuncs(reg renderer.NodeRendererFuncRegisterer) {
	reg.Register(ast.KindDocument, r.renderDocument)
	reg.Register(ast.KindHeading, r.renderHeading)

	reg.Register(ast.KindText, r.renderText)
}

func (r *Renderer) renderDocument(
	w util.BufWriter, source []byte, node ast.Node, entering bool) (ast.WalkStatus, error) {
	return ast.WalkContinue, nil
}

func (r *Renderer) renderHeading(
	w util.BufWriter, source []byte, node ast.Node, entering bool) (ast.WalkStatus, error) {
	if entering {
		w.WriteString("entering heading node\n")
	} else {
		w.WriteString("exiting heading node \n")
	}

	return ast.WalkContinue, nil
}

func (r *Renderer) renderText(
	w util.BufWriter, source []byte, node ast.Node, entering bool) (ast.WalkStatus, error) {
	if !entering {
		return ast.WalkContinue, nil
	}

	n := node.(*ast.Text)
	segment := n.Segment

	w.WriteString(string(segment.Value(source)) + "\n")

	return ast.WalkContinue, nil
}
