package ipd

import (
	"os"
	"fmt"

	"github.com/wcharczuk/go-chart/v2"
)

// -- PUBLIC API --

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
			Padding: chart.Box{Top: 40, Left: 20, Right: 40, Bottom: 20},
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

// PlotTournamentLeaderboardTotal Generates a bar chart of the final cumulative scores
// of all agents in the tournament and saves it as a PNG.
func PlotTournamentLeaderboardTotal(tr TournamentResult, filepath string) error {
	var bars []chart.Value

	for _, agentScore := range tr.Leaderboard {
		bars = append(bars, chart.Value{
			Value: float64(agentScore.TotalPayoff),
			Label: fmt.Sprintf("%s (%d)", agentScore.Name, agentScore.TotalPayoff),
		})
	}

	maxScore := float64(tr.Leaderboard[0].TotalPayoff)
	topBound := maxScore * 1.10

	chartWidth := calculateGraphWidth(&tr)

	graph := chart.BarChart{
		Title: "Tournament Final Scores",
		Background: chart.Style{
			Padding: chart.Box{Top: 40, Left: 20, Right: 40, Bottom: 60},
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
			Range: &chart.ContinuousRange{
				Min: 0.0, 
				Max: topBound,
			},
		},
	}

	f, err := os.Create(filepath)
	if err != nil {
		return err
	}
	defer f.Close()

	return graph.Render(chart.PNG, f)
}


// PlotTournamentLeaderboardAverage Generates a bar chart of the average scores per match
// of all agents in the tournament and saves it as a PNG.
func PlotTournamentLeaderboardAverage(tr TournamentResult, filepath string) error {
	var bars []chart.Value

	for _, agentScore := range tr.Leaderboard {
		agentAveragePayoff := float64(agentScore.TotalPayoff) / float64(agentScore.Matches)
		bars = append(bars, chart.Value{
			Value: float64(agentAveragePayoff),
			Label: fmt.Sprintf("%s (%.2f)", agentScore.Name, agentAveragePayoff),
		})
	}

	maxScore := float64(tr.Leaderboard[0].TotalPayoff) / float64(tr.Leaderboard[0].Matches)
	topBound := maxScore * 1.10

	chartWidth := calculateGraphWidth(&tr)

	graph := chart.BarChart{
		Title: "Tournament Final Scores (Average per match)",
		Background: chart.Style{
			Padding: chart.Box{Top: 40, Left: 20, Right: 40, Bottom: 60},
		},
		Height:   512,
		Width:    chartWidth,
		BarWidth: 60,
		Bars:     bars,
		YAxis: chart.YAxis{
			Name: "Average Score",
			GridMajorStyle: chart.Style{
				StrokeColor: chart.ColorAlternateGray,
				StrokeWidth: 1.0,
			},
			ValueFormatter: chart.FloatValueFormatter,
			Range: &chart.ContinuousRange{
				Min: 0.0, 
				Max: topBound,
			},
		},
	}

	f, err := os.Create(filepath)
	if err != nil {
		return err
	}
	defer f.Close()

	return graph.Render(chart.PNG, f)
}

// -- PRIVATE --
func calculateGraphWidth(tr *TournamentResult) int {
	return max(len(tr.Leaderboard)*80 + 100, 800)
}
