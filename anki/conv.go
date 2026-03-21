package anki

import (
	"bytes"
	"io"

	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/renderer"
	"github.com/yuin/goldmark/util"
)

var engine = goldmark.New(
	goldmark.WithRendererOptions(renderer.WithNodeRenderers(
		util.Prioritized(NewRenderer(), 500),
	)),
)

func Conv(in io.Reader) ([]byte, error) {
	source, err := io.ReadAll(in)

	if err != nil {
		return nil, err
	}

	var buf bytes.Buffer
	if err := engine.Convert(source, &buf); err != nil {
		return nil, err
	}

	return buf.Bytes(), nil
}
