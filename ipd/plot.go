package ipd

import (
	"os"

	"github.com/wcharczuk/go-chart/v2"
)

// PlotMatchProgression generates a line chart showing the cumulative score
// of two agents over the course of a single match and saves it as a PNG.
func PlotMatchProgression(match MatchResult, filepath string) error {
	rounds := len(match.Agent1Payoffs)

	xValues := make([]float64, rounds)
	yValuesAgent1 := make([]float64, rounds)
	yValuesAgent2 := make([]float64, rounds)

	var cumulative1, cumulative2 float64

	for i := 0; i < rounds; i++ {
		xValues[i] = float64(i + 1)

		cumulative1 += float64(match.Agent1Payoffs[i])
		yValuesAgent1[i] = cumulative1

		cumulative2 += float64(match.Agent2Payoffs[i])
		yValuesAgent2[i] = cumulative2
	}

	agent1Series := chart.ContinuousSeries{
		Name:    match.Agent1Name,
		XValues: xValues,
		YValues: yValuesAgent1,
	}

	agent2Series := chart.ContinuousSeries{
		Name:    match.Agent2Name,
		XValues: xValues,
		YValues: yValuesAgent2,
	}

	graph := chart.Chart{
		Title: "Match Score Progression: " + match.Agent1Name + " vs " + match.Agent2Name,
		Background: chart.Style{
			Padding: chart.Box{Top: 40, Left: 20, Right: 20, Bottom: 20},
		},
		XAxis: chart.XAxis{
			Name: "Round",
			GridMajorStyle: chart.Style{
				StrokeColor: chart.ColorAlternateGray,
				StrokeWidth: 1.0,
			},
			ValueFormatter: chart.IntValueFormatter,
		},
		YAxis: chart.YAxis{
			Name: "Cumulative Score",
			GridMajorStyle: chart.Style{
				StrokeColor: chart.ColorAlternateGray,
				StrokeWidth: 1.0,
			},
			ValueFormatter: chart.IntValueFormatter,
		},
		Series: []chart.Series{
			agent1Series,
			agent2Series,
		},
	}

	graph.Elements = []chart.Renderable{
		chart.Legend(&graph),
	}

	f, err := os.Create(filepath)
	if err != nil {
		return err
	}
	defer f.Close()

	return graph.Render(chart.PNG, f)
}

// PlotTournamentLeaderboard generates a bar chart of the final cumulative scores
// of all agents in the tournament and saves it as a PNG.
func PlotTournamentLeaderboard(tr TournamentResult, filepath string) error {
	var bars []chart.Value

	for _, agentScore := range tr.Leaderboard {
		bars = append(bars, chart.Value{
			Value: float64(agentScore.TotalPayoff),
			Label: agentScore.Name,
		})
	}

	chartWidth := len(tr.Leaderboard)*80 + 100
	if chartWidth < 800 {
		chartWidth = 800 // Fallback minimum width
	}

	graph := chart.BarChart{
		Title: "Tournament Final Scores",
		Background: chart.Style{
			Padding: chart.Box{Top: 40, Left: 20, Right: 20, Bottom: 20},
		},
		Height:   512,
		Width:    chartWidth,
		BarWidth: 60,
		Bars:     bars,
		YAxis: chart.YAxis{
			Name: "Total Score",
			GridMajorStyle: chart.Style{
				StrokeColor: chart.ColorAlternateGray,
				StrokeWidth: 1.0,
			},
			ValueFormatter: chart.IntValueFormatter,
		},
	}

	f, err := os.Create(filepath)
	if err != nil {
		return err
	}
	defer f.Close()

	return graph.Render(chart.PNG, f)
}
