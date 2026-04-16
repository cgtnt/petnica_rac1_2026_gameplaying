package ipd

import (
	"fmt"
	"os"
	"sort"
	"text/tabwriter"
)

// -- PUBLIC API --

// AgentScore Tracks cumulative payoff of an agent.
type AgentScore struct {
	Name string
	TotalPayoff Payoff
	Matches int
}

// TournamentResult Holds the final aggregated scores and all individual match logs.
type TournamentResult struct {
	Leaderboard []AgentScore
	Matches     []MatchResult
}

// RunTournament Executes a round-robin tournament where each agent plays agains every other agent exactly once.
func RunTournament(agents []Agent, config MatchConfig) TournamentResult {
	if len(agents) < 2 {
		panic("Tournmant requires at least 2 agents")
	}

	totalPayoffs := make([]Payoff, len(agents))
	matchCounts := make([]int, len(agents))

	numMatches := (len(agents) * (len(agents) - 1))/2
	allMatchResults := make([]MatchResult, 0, numMatches)

	for a1Idx := 0; a1Idx < len(agents); a1Idx++ {
		for a2Idx := a1Idx + 1; a2Idx < len(agents); a2Idx++ {
			agent1 := agents[a1Idx]
			agent2 := agents[a2Idx]

			result := RunMatch(agent1, agent2, config)

			totalPayoffs[a1Idx] += result.Agent1TotalPayoff
			totalPayoffs[a2Idx] += result.Agent2TotalPayoff

			matchCounts[a1Idx]++
			matchCounts[a2Idx]++

			allMatchResults = append(allMatchResults, result)
		}
	}

	leaderboard := make([]AgentScore, 0, len(agents))
	for aIdx, agent := range agents {
		name := agent.Name()
		leaderboard = append(leaderboard, AgentScore{
			Name:       name,
			TotalPayoff: totalPayoffs[aIdx],
			Matches:    matchCounts[aIdx],
		})
	}

	sort.SliceStable(leaderboard, func(i, j int) bool {
		return leaderboard[i].TotalPayoff > leaderboard[j].TotalPayoff
	})

	return TournamentResult{
		Leaderboard: leaderboard,
		Matches:     allMatchResults,
	}
}

// PrintLeaderboard Formats the tournament results into a CLI table.
func PrintLeaderboard(tr TournamentResult) {
	w := tabwriter.NewWriter(os.Stdout, 0, 0, 3, ' ', 0)

	fmt.Fprintln(w, "Rank\tAgent Name\tTotal Score\tAvg Score/Match")
	fmt.Fprintln(w, "----\t----------\t-----------\t---------------")

	for i, s := range tr.Leaderboard {
		avg := 0.0
		if s.Matches > 0 {
			avg = float64(s.TotalPayoff) / float64(s.Matches)
		}
		fmt.Fprintf(w, "%d\t%s\t%d\t%.2f\n", i+1, s.Name, s.TotalPayoff, avg)
	}

	w.Flush()
}
