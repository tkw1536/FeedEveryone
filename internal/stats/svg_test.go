//spellchecker:words stats
package stats_test

//spellchecker:words strings testing feedeveryone internal stats
import (
	"strings"
	"testing"

	"go.tkw01536.de/feedeveryone/internal/stats"
)

func TestLineChart_RenderSVG(t *testing.T) {
	t.Parallel()

	chart := stats.LineChart{
		Title:    "Test <Chart>",
		Subtitle: "2023-02 to 2023-04",
		YLabel:   "Share (%)",
		Labels:   []string{"2023-02", "2023-03", "2023-04"},
		Series: []stats.Series{
			{Name: "Vegan", Color: "#2e7d32", Values: []float64{25, 35, 45}},
		},
		YMin:    0,
		YMax:    100,
		YFormat: func(v float64) string { return "val" },
	}

	got := string(chart.RenderSVG())
	for _, want := range []string{
		"<svg",
		"role=\"img\"",
		"Test &lt;Chart&gt;",
		"<polyline",
		"Vegan",
		"2023-02",
		"2023-04",
		"</svg>",
	} {
		if !strings.Contains(got, want) {
			t.Errorf("RenderSVG() missing %q in:\n%s", want, got)
		}
	}
}

func TestLineChart_RenderSVG_Empty(t *testing.T) {
	t.Parallel()

	var chart stats.LineChart
	if got := chart.RenderSVG(); got != "" {
		t.Errorf("RenderSVG() on empty chart = %q, want empty", got)
	}
}
