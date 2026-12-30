//spellchecker:words stats
package stats_test

//spellchecker:words strings testing feedeveryone internal stats
import (
	"strings"
	"testing"

	"go.tkw01536.de/feedeveryone/internal/stats"
)

func TestHorizontalBarChart_RenderSVG(t *testing.T) {
	t.Parallel()

	chart := stats.HorizontalBarChart{
		Title: "Dietary <mix>",
		Bars: []stats.Bar{
			{Label: "Vegan", Value: 40, Color: "#2e7d32"},
			{Label: "Meat", Value: 30, Color: "#cf222e"},
		},
		Max:    100,
		Format: func(v float64) string { return "40%" },
	}
	got := string(chart.RenderSVG())
	for _, want := range []string{"<svg", "role=\"img\"", "Dietary &lt;mix&gt;", "Vegan", "Meat", "40%", "</svg>"} {
		if !strings.Contains(got, want) {
			t.Errorf("HorizontalBarChart.RenderSVG() missing %q", want)
		}
	}
}

func TestVerticalBarChart_RenderSVG(t *testing.T) {
	t.Parallel()

	chart := stats.VerticalBarChart{
		Title: "Weekdays",
		Bars: []stats.Bar{
			{Label: "Mon", Value: 3.2, Color: "#0969da"},
			{Label: "Fri", Value: 2.1, Color: "#0969da"},
		},
		Max:    4,
		Format: func(v float64) string { return "3.2" },
	}
	got := string(chart.RenderSVG())
	for _, want := range []string{"<svg", "role=\"img\"", "Weekdays", "Mon", "Fri", "3.2", "</svg>"} {
		if !strings.Contains(got, want) {
			t.Errorf("VerticalBarChart.RenderSVG() missing %q", want)
		}
	}
}

func TestBarCharts_Empty(t *testing.T) {
	t.Parallel()

	if got := (stats.HorizontalBarChart{}).RenderSVG(); got != "" {
		t.Errorf("expected empty horizontal SVG, got %q", got)
	}
	if got := (stats.VerticalBarChart{}).RenderSVG(); got != "" {
		t.Errorf("expected empty vertical SVG, got %q", got)
	}
	if got := (stats.StackedBarChart{}).RenderSVG(); got != "" {
		t.Errorf("expected empty stacked SVG, got %q", got)
	}
}

func TestStackedBarChart_RenderSVG(t *testing.T) {
	t.Parallel()

	chart := stats.StackedBarChart{
		Title: "Dietary by weekday",
		Legend: []stats.Series{
			{Name: "Vegan", Color: "#2e7d32"},
			{Name: "Fish", Color: "#8250df"},
		},
		Bars: []stats.StackedBar{
			{
				Label: "Fri",
				Segments: []stats.StackedSegment{
					{Label: "Vegan", Value: 20, Color: "#2e7d32"},
					{Label: "Fish", Value: 80, Color: "#8250df"},
				},
			},
		},
	}
	got := string(chart.RenderSVG())
	for _, want := range []string{"<svg", "role=\"img\"", "Dietary by weekday", "Fri", "80%", "Vegan", "Fish", "</svg>"} {
		if !strings.Contains(got, want) {
			t.Errorf("StackedBarChart.RenderSVG() missing %q", want)
		}
	}
}
