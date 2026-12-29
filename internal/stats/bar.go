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

// Bar represents a single bar in a bar chart.
type Bar struct {
	Label string
	Value float64
	Color string
}

// HorizontalBarChart holds data for a horizontal bar chart SVG.
type HorizontalBarChart struct {
	Title  string
	Bars   []Bar
	Max    float64
	Format func(float64) string
}

// RenderSVG renders the horizontal bar chart as an accessible, theme-aware inline SVG.
func (c HorizontalBarChart) RenderSVG() template.HTML {
	n := len(c.Bars)
	if n == 0 || c.Max <= 0 {
		return ""
	}

	vFmt := c.Format
	if vFmt == nil {
		vFmt = func(v float64) string { return fmt.Sprintf("%.1f", v) }
	}

	const (
		width  = 460.0
		padL   = 100.0
		padR   = 56.0
		padT   = 12.0
		padB   = 12.0
		rowH   = 36.0
		barH   = 22.0
		trackW = width - padL - padR
	)
	height := padT + padB + float64(n)*rowH

	var b strings.Builder
	titleEsc := html.EscapeString(c.Title)
	fmt.Fprintf(&b,
		"<svg class=\"stats-svg\" role=\"img\" aria-label=\"%s\" viewBox=\"0 0 %.0f %.0f\" xmlns=\"http://www.w3.org/2000/svg\">\n",
		titleEsc, width, height,
	)
	fmt.Fprintf(&b, "<title>%s</title>\n", titleEsc)

	for i, bar := range c.Bars {
		y := padT + float64(i)*rowH + (rowH-barH)/2
		pct := math.Max(0, math.Min(1, bar.Value/c.Max))
		bw := pct * trackW
		lbl := html.EscapeString(bar.Label)
		val := html.EscapeString(vFmt(bar.Value))
		color := html.EscapeString(bar.Color)

		fmt.Fprintf(&b,
			"<text x=\"%.1f\" y=\"%.1f\" font-size=\"13\" fill=\"var(--text)\" text-anchor=\"end\">%s</text>\n",
			padL-10, y+barH/2+4.5, lbl,
		)
		fmt.Fprintf(&b,
			"<rect x=\"%.1f\" y=\"%.1f\" width=\"%.1f\" height=\"%.1f\" rx=\"4\" fill=\"var(--surface)\" stroke=\"var(--border)\" stroke-width=\"1\"/>\n",
			padL, y, trackW, barH,
		)
		if bw > 0 {
			fmt.Fprintf(&b,
				"<rect x=\"%.1f\" y=\"%.1f\" width=\"%.1f\" height=\"%.1f\" rx=\"4\" fill=\"%s\"><title>%s: %s</title></rect>\n",
				padL, y, bw, barH, color, lbl, val,
			)
		}
		fmt.Fprintf(&b,
			"<text x=\"%.1f\" y=\"%.1f\" font-size=\"13\" font-weight=\"600\" fill=\"var(--text)\">%s</text>\n",
			padL+trackW+8, y+barH/2+4.5, val,
		)
	}

	b.WriteString("</svg>")
	return template.HTML(b.String()) //nolint:gosec // SVG elements and labels are escaped with html.EscapeString
}

// VerticalBarChart holds data for a vertical bar chart SVG.
type VerticalBarChart struct {
	Title  string
	Bars   []Bar
	Max    float64
	Format func(float64) string
}

// RenderSVG renders the vertical bar chart as an accessible, theme-aware inline SVG.
func (c VerticalBarChart) RenderSVG() template.HTML {
	n := len(c.Bars)
	if n == 0 || c.Max <= 0 {
		return ""
	}

	vFmt := c.Format
	if vFmt == nil {
		vFmt = func(v float64) string { return fmt.Sprintf("%.1f", v) }
	}

	const (
		width  = 460.0
		height = 204.0
		padL   = 20.0
		padR   = 20.0
		padT   = 28.0
		padB   = 32.0
		plotW  = width - padL - padR
		plotH  = height - padT - padB
	)

	slotW := plotW / float64(n)
	barW := math.Min(56, slotW*0.62)

	var b strings.Builder
	titleEsc := html.EscapeString(c.Title)
	fmt.Fprintf(&b,
		"<svg class=\"stats-svg\" role=\"img\" aria-label=\"%s\" viewBox=\"0 0 %.0f %.0f\" xmlns=\"http://www.w3.org/2000/svg\">\n",
		titleEsc, width, height,
	)
	fmt.Fprintf(&b, "<title>%s</title>\n", titleEsc)

	// Baseline
	fmt.Fprintf(&b,
		"<line x1=\"%.1f\" y1=\"%.1f\" x2=\"%.1f\" y2=\"%.1f\" stroke=\"var(--border)\" stroke-width=\"1\"/>\n",
		padL, padT+plotH, padL+plotW, padT+plotH,
	)

	for i, bar := range c.Bars {
		cx := padL + (float64(i)+0.5)*slotW
		pct := math.Max(0, math.Min(1, bar.Value/c.Max))
		bh := pct * plotH
		y := padT + plotH - bh
		lbl := html.EscapeString(bar.Label)
		val := html.EscapeString(vFmt(bar.Value))
		color := html.EscapeString(bar.Color)

		if bh > 0 {
			fmt.Fprintf(&b,
				"<rect x=\"%.1f\" y=\"%.1f\" width=\"%.1f\" height=\"%.1f\" rx=\"4\" fill=\"%s\"><title>%s: %s</title></rect>\n",
				cx-barW/2, y, barW, bh, color, lbl, val,
			)
		}
		fmt.Fprintf(&b,
			"<text x=\"%.1f\" y=\"%.1f\" font-size=\"13\" font-weight=\"600\" fill=\"var(--text)\" text-anchor=\"middle\">%s</text>\n",
			cx, y-6, val,
		)
		fmt.Fprintf(&b,
			"<text x=\"%.1f\" y=\"%.1f\" font-size=\"13\" fill=\"var(--muted)\" text-anchor=\"middle\">%s</text>\n",
			cx, padT+plotH+20, lbl,
		)
	}

	b.WriteString("</svg>")
	return template.HTML(b.String()) //nolint:gosec // SVG elements and labels are escaped with html.EscapeString
}

// StackedSegment represents one colored segment in a stacked bar.
type StackedSegment struct {
	Label string
	Value float64
	Color string
}

// StackedBar represents a single stacked column (segments sum to 100%).
type StackedBar struct {
	Label    string
	Segments []StackedSegment
}

// StackedBarChart holds data for a 100% stacked vertical bar chart SVG.
type StackedBarChart struct {
	Title  string
	Bars   []StackedBar
	Legend []Series
}

// RenderSVG renders the stacked bar chart as an accessible, theme-aware inline SVG.
func (c StackedBarChart) RenderSVG() template.HTML {
	n := len(c.Bars)
	if n == 0 {
		return ""
	}

	const (
		width  = 460.0
		height = 224.0
		padL   = 44.0
		padR   = 16.0
		padT   = 14.0
		padB   = 56.0
		plotW  = width - padL - padR
		plotH  = height - padT - padB
	)

	slotW := plotW / float64(n)
	barW := math.Min(56, slotW*0.62)

	var b strings.Builder
	titleEsc := html.EscapeString(c.Title)
	fmt.Fprintf(&b,
		"<svg class=\"stats-svg stats-stacked-svg\" role=\"img\" aria-label=\"%s\" viewBox=\"0 0 %.0f %.0f\" xmlns=\"http://www.w3.org/2000/svg\">\n",
		titleEsc, width, height,
	)
	fmt.Fprintf(&b, "<title>%s</title>\n", titleEsc)

	// Y grid lines at 0%, 50%, 100%
	for _, pct := range []float64{0, 50, 100} {
		y := padT + plotH - (pct/100)*plotH
		fmt.Fprintf(&b,
			"<line x1=\"%.1f\" y1=\"%.1f\" x2=\"%.1f\" y2=\"%.1f\" stroke=\"var(--border)\" stroke-width=\"1\"/>\n",
			padL, y, padL+plotW, y,
		)
		fmt.Fprintf(&b,
			"<text x=\"%.1f\" y=\"%.1f\" font-size=\"11\" fill=\"var(--muted)\" text-anchor=\"end\">%.0f%%</text>\n",
			padL-8, y+4, pct,
		)
	}

	for i, bar := range c.Bars {
		cx := padL + (float64(i)+0.5)*slotW
		barLbl := html.EscapeString(bar.Label)
		total := 0.0
		for _, seg := range bar.Segments {
			if seg.Value > 0 {
				total += seg.Value
			}
		}

		if total > 0 {
			yBottom := padT + plotH
			for _, seg := range bar.Segments {
				if seg.Value <= 0 {
					continue
				}
				pct := 100 * seg.Value / total
				sh := (pct / 100) * plotH
				y := yBottom - sh
				segLbl := html.EscapeString(seg.Label)
				segColor := html.EscapeString(seg.Color)
				valStr := fmt.Sprintf("%.1f%%", pct)
				fmt.Fprintf(&b,
					"<rect x=\"%.1f\" y=\"%.1f\" width=\"%.1f\" height=\"%.1f\" fill=\"%s\" data-idx=\"%d\" data-cx=\"%.1f\" data-label=\"%s\" data-series=\"%s\" data-value=\"%s\" data-color=\"%s\"><title>%s · %s: %s</title></rect>\n",
					cx-barW/2, y, barW, sh, segColor, i, cx, barLbl, segLbl, valStr, segColor, barLbl, segLbl, valStr,
				)
				if pct >= 11 {
					fmt.Fprintf(&b,
						"<text x=\"%.1f\" y=\"%.1f\" font-size=\"11\" font-weight=\"600\" fill=\"#ffffff\" text-anchor=\"middle\">%.0f%%</text>\n",
						cx, y+sh/2+4, pct,
					)
				}
				yBottom = y
			}
		}

		fmt.Fprintf(&b,
			"<text x=\"%.1f\" y=\"%.1f\" font-size=\"13\" fill=\"var(--muted)\" text-anchor=\"middle\">%s</text>\n",
			cx, padT+plotH+20, barLbl,
		)
	}

	// Bottom legend
	lx := padL
	ly := height - 10
	for _, s := range c.Legend {
		fmt.Fprintf(&b,
			"<rect x=\"%.1f\" y=\"%.1f\" width=\"12\" height=\"8\" rx=\"2\" fill=\"%s\"/>\n",
			lx, ly-9, html.EscapeString(s.Color),
		)
		fmt.Fprintf(&b,
			"<text x=\"%.1f\" y=\"%.1f\" font-size=\"12\" fill=\"var(--text)\">%s</text>\n",
			lx+16, ly-1, html.EscapeString(s.Name),
		)
		lx += 30 + float64(len([]rune(s.Name)))*7.6
	}

	b.WriteString("</svg>")
	return template.HTML(b.String()) //nolint:gosec // SVG elements and labels are escaped with html.EscapeString
}
