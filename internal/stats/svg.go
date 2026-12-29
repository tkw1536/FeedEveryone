//spellchecker:words stats
package stats

//spellchecker:words fmt html math strings template
import (
	"fmt"
	"html"
	"html/template"
	"math"
	"strings"
)

// Series represents a single plotted line series.
type Series struct {
	Name   string
	Color  string
	Values []float64
}

// LineChart holds the configuration and data for a line chart SVG.
type LineChart struct {
	Title    string
	Subtitle string
	YLabel   string
	Labels   []string
	Series   []Series
	YMin     float64
	YMax     float64
	YFormat  func(float64) string
}

// RenderSVG renders the line chart as an accessible, theme-aware inline SVG.
func (c LineChart) RenderSVG() template.HTML {
	const (
		width = 860.0
		padL  = 76.0
		padR  = 24.0
		padB  = 76.0
		ticks = 5
	)
	padT := 20.0
	if c.Subtitle != "" {
		padT = 44.0
	}
	height := 336.0 + padT
	plotW := width - padL - padR
	plotH := height - padT - padB

	n := len(c.Labels)
	if n == 0 || c.YMax <= c.YMin {
		return ""
	}

	yFmt := c.YFormat
	if yFmt == nil {
		yFmt = func(v float64) string { return fmt.Sprintf("%.1f", v) }
	}

	xPos := func(i int) float64 {
		if n == 1 {
			return padL + plotW/2
		}
		return padL + (float64(i)/float64(n-1))*plotW
	}
	yPos := func(v float64) float64 {
		clamped := math.Max(c.YMin, math.Min(c.YMax, v))
		return padT + plotH - ((clamped-c.YMin)/(c.YMax-c.YMin))*plotH
	}

	var b strings.Builder
	titleEsc := html.EscapeString(c.Title)
	subEsc := html.EscapeString(c.Subtitle)

	fmt.Fprintf(&b,
		"<svg class=\"stats-svg\" role=\"img\" aria-label=\"%s\" viewBox=\"0 0 %.0f %.0f\" xmlns=\"http://www.w3.org/2000/svg\">\n",
		titleEsc, width, height,
	)
	fmt.Fprintf(&b, "<title>%s</title>\n", titleEsc)
	if c.Subtitle != "" {
		fmt.Fprintf(&b, "<text x=\"%.0f\" y=\"22\" font-size=\"14\" fill=\"var(--muted)\">%s</text>\n", padL, subEsc)
	}

	// Horizontal grid lines and Y axis tick labels
	for t := 0; t <= ticks; t++ {
		val := c.YMin + (c.YMax-c.YMin)*float64(t)/float64(ticks)
		y := yPos(val)
		fmt.Fprintf(&b,
			"<line x1=\"%.1f\" y1=\"%.1f\" x2=\"%.1f\" y2=\"%.1f\" stroke=\"var(--border)\" stroke-width=\"1\"/>\n",
			padL, y, padL+plotW, y,
		)
		fmt.Fprintf(&b,
			"<text x=\"%.1f\" y=\"%.1f\" font-size=\"13\" fill=\"var(--muted)\" text-anchor=\"end\">%s</text>\n",
			padL-10, y+4.5, html.EscapeString(yFmt(val)),
		)
	}

	// X axis ticks (first, last, January, July)
	for i, lbl := range c.Labels {
		if i == 0 || i == n-1 || strings.HasSuffix(lbl, "-01") || strings.HasSuffix(lbl, "-07") {
			x := xPos(i)
			fmt.Fprintf(&b,
				"<line x1=\"%.1f\" y1=\"%.1f\" x2=\"%.1f\" y2=\"%.1f\" stroke=\"var(--muted)\" stroke-width=\"1\"/>\n",
				x, padT+plotH, x, padT+plotH+6,
			)
			fmt.Fprintf(&b,
				"<text x=\"%.1f\" y=\"%.1f\" font-size=\"13\" fill=\"var(--muted)\" text-anchor=\"middle\">%s</text>\n",
				x, padT+plotH+23, html.EscapeString(lbl),
			)
		}
	}

	// Crosshair line (revealed by JS on hover/touch)
	fmt.Fprintf(&b,
		"<line class=\"stats-crosshair\" x1=\"0\" y1=\"%.1f\" x2=\"0\" y2=\"%.1f\" stroke=\"var(--muted)\" stroke-width=\"1\" stroke-dasharray=\"4 3\" visibility=\"hidden\"/>\n",
		padT, padT+plotH,
	)

	// Series lines and hover points
	for _, s := range c.Series {
		if len(s.Values) != n {
			continue
		}
		var pts strings.Builder
		for i, v := range s.Values {
			if i > 0 {
				pts.WriteByte(' ')
			}
			fmt.Fprintf(&pts, "%.1f,%.1f", xPos(i), yPos(v))
		}
		fmt.Fprintf(&b,
			"<polyline fill=\"none\" stroke=\"%s\" stroke-width=\"2.4\" stroke-linejoin=\"round\" stroke-linecap=\"round\" points=\"%s\"/>\n",
			html.EscapeString(s.Color), pts.String(),
		)
		sName := html.EscapeString(s.Name)
		sColor := html.EscapeString(s.Color)
		for i, v := range s.Values {
			vFmt := html.EscapeString(yFmt(v))
			lblEsc := html.EscapeString(c.Labels[i])
			fmt.Fprintf(&b,
				"<circle cx=\"%.1f\" cy=\"%.1f\" r=\"3\" fill=\"%s\" data-idx=\"%d\" data-label=\"%s\" data-series=\"%s\" data-value=\"%s\" data-color=\"%s\"><title>%s · %s: %s</title></circle>\n",
				xPos(i), yPos(v), sColor, i, lblEsc, sName, vFmt, sColor, lblEsc, sName, vFmt,
			)
		}
	}

	// Y axis label
	if c.YLabel != "" {
		cy := padT + plotH/2
		fmt.Fprintf(&b,
			"<text x=\"18\" y=\"%.1f\" font-size=\"13\" fill=\"var(--muted)\" text-anchor=\"middle\" transform=\"rotate(-90 18 %.1f)\">%s</text>\n",
			cy, cy, html.EscapeString(c.YLabel),
		)
	}

	// Bottom legend
	lx := padL
	ly := height - 18
	for _, s := range c.Series {
		fmt.Fprintf(&b,
			"<rect x=\"%.1f\" y=\"%.1f\" width=\"14\" height=\"5\" rx=\"2.5\" fill=\"%s\"/>\n",
			lx, ly-9, html.EscapeString(s.Color),
		)
		fmt.Fprintf(&b,
			"<text x=\"%.1f\" y=\"%.1f\" font-size=\"14\" fill=\"var(--text)\">%s</text>\n",
			lx+20, ly-2, html.EscapeString(s.Name),
		)
		lx += 42 + float64(len([]rune(s.Name)))*8.6
	}

	b.WriteString("</svg>")
	return template.HTML(b.String()) //nolint:gosec // SVG elements and labels are escaped with html.EscapeString
}
