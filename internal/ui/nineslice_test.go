package ui

import (
	"image/color"
	"testing"

	"github.com/hajimehoshi/ebiten/v2"
)

func TestDrawTrianglesSupport(t *testing.T) {
	dst := ebiten.NewImage(100, 100)
	src := ebiten.NewImage(16, 16)
	src.Fill(color.White)

	vertices := []ebiten.Vertex{
		{DstX: 0, DstY: 0, SrcX: 0, SrcY: 0, ColorR: 1, ColorG: 1, ColorB: 1, ColorA: 1},
		{DstX: 50, DstY: 0, SrcX: 16, SrcY: 0, ColorR: 1, ColorG: 1, ColorB: 1, ColorA: 1},
		{DstX: 0, DstY: 50, SrcX: 0, SrcY: 16, ColorR: 1, ColorG: 1, ColorB: 1, ColorA: 1},
		{DstX: 50, DstY: 50, SrcX: 16, SrcY: 16, ColorR: 1, ColorG: 1, ColorB: 1, ColorA: 1},
	}
	indices := []uint16{0, 1, 2, 1, 3, 2}

	var op ebiten.DrawTrianglesOptions
	dst.DrawTriangles(vertices, indices, src, &op)
}
