package main

import (
	"strings"
	"testing"
)

func TestSVGDimAttribute(t *testing.T) {
	cases := []struct {
		name string
		line string
		curX int
		curY int
		want string
	}{
		{
			name: "dim line",
			line: "GH",
			curY: 1,
			want: `style="fill-opacity:0.5;">GH</tspan>`,
		},
		{
			name: "dim after cursor",
			line: "XGH",
			curX: 0,
			curY: 0,
			want: `style="fill-opacity:0.5;">GH</tspan>`,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			opts := createTestSVGConfig()
			opts.CursorBlink = false
			rowColors := make([]CharStyle, len(tc.line))
			for i := range rowColors {
				rowColors[i] = CharStyle{Dim: true}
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
