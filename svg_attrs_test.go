package main

import (
	"strings"
	"testing"
)

func TestSVGTextAttributes(t *testing.T) {
	cases := []struct {
		name  string
		line  string
		style CharStyle
		curX  int
		curY  int
		want  string
	}{
		{
			name:  "bold",
			line:  "AB",
			style: CharStyle{Bold: true},
			curY:  1,
			want:  `style="font-weight:bold;">AB</tspan>`,
		},
		{
			name:  "italic",
			line:  "CD",
			style: CharStyle{Italic: true},
			curY:  1,
			want:  `style="font-style:italic;">CD</tspan>`,
		},
		{
			name:  "underline",
			line:  "EF",
			style: CharStyle{Underline: true},
			curY:  1,
			want:  `style="text-decoration:underline;">EF</tspan>`,
		},
		{
			name:  "dim",
			line:  "GH",
			style: CharStyle{Dim: true},
			curY:  1,
			want:  `style="fill-opacity:0.5;">GH</tspan>`,
		},
		{
			name:  "dim after cursor",
			line:  "XGH",
			style: CharStyle{Dim: true},
			curX:  0,
			curY:  0,
			want:  `style="fill-opacity:0.5;">GH</tspan>`,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			opts := createTestSVGConfig()
			opts.CursorBlink = false
			rowColors := make([]CharStyle, len(tc.line))
			for i := range rowColors {
				rowColors[i] = tc.style
			}
			opts.Frames = []SVGFrame{{
				Lines:      []string{tc.line},
				LineColors: [][]CharStyle{rowColors},
				CursorX:    tc.curX,
				CursorY:    tc.curY,
				CursorChar: "\u2588",
				CharWidth:  20,
				CharHeight: 24,
			}}

			got := NewSVGGenerator(opts).Generate()
			if !strings.Contains(got, tc.want) {
				t.Fatalf("expected SVG to contain %q\ngot:\n%s", tc.want, got)
			}
		})
	}
}
