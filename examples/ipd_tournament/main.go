package main

import (
	"log"
	"math/rand"
	"time"

	"github.com/cgtnt/petnica_rac1_2026_gameplaying/ipd"
)

// -- AGENT IMPLEMENTATIONS --

// Always Cooperate
type AlwaysCooperateAgent struct{}

func (a *AlwaysCooperateAgent) Name() string { return "Always Cooperate" }
func (a *AlwaysCooperateAgent) Play(ctx ipd.TurnContext) ipd.Action {
	return ipd.ActionCooperate
}

// Always Defect
type AlwaysDefectAgent struct{}

func (a *AlwaysDefectAgent) Name() string { return "Always Defect" }
func (a *AlwaysDefectAgent) Play(ctx ipd.TurnContext) ipd.Action {
	return ipd.ActionDefect
}

// Random (50/50 chance)
type RandomAgent struct{}

func (a *RandomAgent) Name() string { return "Random" }
func (a *RandomAgent) Play(ctx ipd.TurnContext) ipd.Action {
	if rand.Intn(2) == 0 {
		return ipd.ActionCooperate
	}
	return ipd.ActionDefect
}

// 4. Grudger (Cooperates until the opponent defects once, then defects forever)
type GrudgerAgent struct{}

func (a *GrudgerAgent) Name() string { return "Grudger" }
func (a *GrudgerAgent) Play(ctx ipd.TurnContext) ipd.Action {
	historyLen := ctx.OpponentActionHistory.Len()
	
	for i := 0; i < historyLen; i++ {
		if ctx.OpponentActionHistory.At(i) == ipd.ActionDefect {
			return ipd.ActionDefect // The grudge is held
		}
	}
	
	return ipd.ActionCooperate
}


// -- MAIN EXECUTION --

func main() {
	// Seed the random number generator for the RandomAgent
	rand.Seed(time.Now().UnixNano())

	// 1. Instantiate the agents
	agents := []ipd.Agent{
		&AlwaysCooperateAgent{},
		&AlwaysDefectAgent{},
		&RandomAgent{},
		&GrudgerAgent{},
		&AlwaysCooperateAgent{},
		&AlwaysCooperateAgent{},
		&AlwaysCooperateAgent{},
		&AlwaysCooperateAgent{},
		&AlwaysCooperateAgent{},
		&AlwaysCooperateAgent{},
		&AlwaysCooperateAgent{},
		&AlwaysCooperateAgent{},
		&AlwaysCooperateAgent{},
		&AlwaysCooperateAgent{},
		&AlwaysCooperateAgent{},
		&AlwaysCooperateAgent{},
		&AlwaysCooperateAgent{},
		&AlwaysCooperateAgent{},
		&AlwaysCooperateAgent{},
		&AlwaysCooperateAgent{},
		&AlwaysCooperateAgent{},
		&AlwaysDefectAgent{},
		&AlwaysDefectAgent{},
		&AlwaysDefectAgent{},
		&AlwaysDefectAgent{},
		&AlwaysDefectAgent{},
		&AlwaysDefectAgent{},
		&AlwaysDefectAgent{},
		&AlwaysDefectAgent{},
		&AlwaysDefectAgent{},
		&AlwaysDefectAgent{},
		&AlwaysDefectAgent{},
		&AlwaysDefectAgent{},
		&AlwaysDefectAgent{},
		&AlwaysDefectAgent{},
		&AlwaysDefectAgent{},
		&AlwaysDefectAgent{},
		&AlwaysDefectAgent{},
	}

	// 2. Configure the tournament
	config := ipd.MatchConfig{
		TotalRounds: 200,
	}

	// 3. Execute the tournament
	log.Println("Running tournament...")
	results := ipd.RunTournament(agents, config)

	// 4. Print results to the terminal
	log.Println("Tournament complete. Final standings:")
	ipd.PrintLeaderboard(results)

	// 5. Generate a bar chart of the total scores for each agent
	err := ipd.PlotTournamentLeaderboardTotal(results, "tournament_leaderboard.png")
	if err != nil {
		log.Fatalf("Failed to plot leaderboard: %v", err)
	}
	log.Println("Generated tournament_leaderboard.png")

	// Generate a bar chart of the average score per match for each agent
	err = ipd.PlotTournamentLeaderboardAverage(results, "tournament_leaderboard_avg.png")
	if err != nil {
		log.Fatalf("Failed to plot leaderboard: %v", err)
	}
	log.Println("Generated tournament_leaderboard_avg.png")

	// 6. Find a specific, interesting match to plot (Grudger vs Random)
	for _, match := range results.Matches {
		isGrudger := match.Agent1Name == "Grudger" || match.Agent2Name == "Grudger"
		isRandom := match.Agent1Name == "Random" || match.Agent2Name == "Random"

		if isGrudger && isRandom {
			err := ipd.PlotMatchProgression(match, "grudger_vs_random.png")
			if err != nil {
				log.Fatalf("Failed to plot match progression: %v", err)
			}
			log.Println("Generated grudger_vs_random.png")
			break
		}
	}
}
