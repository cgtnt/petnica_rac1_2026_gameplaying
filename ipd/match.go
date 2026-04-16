package ipd

import "fmt"

// -- PUBLIC API --

// MatchConfig Configuration for one match between two agents.
type MatchConfig struct {
	TotalRounds int
}

// MatchResult Result of one match between two agents.
type MatchResult struct {
	Agent1Name string 
	Agent2Name string 
	Agent1History []Action
	Agent2History []Action
	Agent1TotalPayoff Payoff 
	Agent2TotalPayoff Payoff
	Agent1Payoffs  []Payoff
	Agent2Payoffs  []Payoff
}

// MatchState Global state of a match between two agents.
type MatchState struct {
	RoundNumber int
	Agent1History []Action
	Agent2History []Action
	Agent1Payoffs  []Payoff
	Agent2Payoffs  []Payoff
}

// RunMatch Runs a match between two agents.
func RunMatch(agent1, agent2 Agent, config MatchConfig) MatchResult {
	state := MatchState{
		RoundNumber: 0,
		Agent1History: make([]Action, 0, config.TotalRounds),
		Agent2History: make([]Action, 0, config.TotalRounds),
		Agent1Payoffs: make([]Payoff, 0, config.TotalRounds),
		Agent2Payoffs: make([]Payoff, 0, config.TotalRounds),
	}

	for round := 1; round <= config.TotalRounds; round++ {
		state.RoundNumber = round

		agent1Ctx := TurnContext{
			CurrentRoundNumber: state.RoundNumber,
			MyActionHistory: readOnlyActionHistory{state.Agent1History},
			OpponentActionHistory: readOnlyActionHistory{state.Agent2History},
		}

		agent2Ctx := TurnContext{
			CurrentRoundNumber: state.RoundNumber,
			MyActionHistory: readOnlyActionHistory{state.Agent2History},
			OpponentActionHistory: readOnlyActionHistory{state.Agent1History},
		}

		agent1Action := agent1.Play(agent1Ctx)
		agent2Action := agent2.Play(agent2Ctx)

		payoff1, payoff2 := evaluateRound(agent1Action, agent2Action)

		state.Agent1Payoffs = append(state.Agent1Payoffs, payoff1)
		state.Agent2Payoffs = append(state.Agent2Payoffs, payoff2)

		state.Agent1History = append(state.Agent1History, agent1Action)
		state.Agent2History = append(state.Agent2History, agent2Action)
	}

	return MatchResult{
		Agent1Name: agent1.Name(),
		Agent2Name: agent2.Name(),
		Agent1History: state.Agent1History,
		Agent2History: state.Agent2History,
		Agent1TotalPayoff: sumPayoffs(state.Agent1Payoffs),
		Agent2TotalPayoff: sumPayoffs(state.Agent2Payoffs),
		Agent1Payoffs: state.Agent1Payoffs,
		Agent2Payoffs: state.Agent2Payoffs,
	}
}


// -- PRIVATE --

// readOnlyActionHistory Implements the ActionHistory interface, hides the actual []Action history to prevent the agent from infering how many rounds are left from the capacity of []Action.
type readOnlyActionHistory struct {
	history []Action
}

func (h readOnlyActionHistory) At(round int) Action {
	if (round >= len(h.history)) {
		panic(fmt.Sprintf("Round index for action history is out of bounds. Can get rounds in range 0 to %d (included)", len(h.history)-1))
	}

	return h.history[round]
}

func (h readOnlyActionHistory) Len() int {
	return len(h.history)
}

// evaluateRound Calculates the score for both agents based on their actions in one round.
func evaluateRound(action1, action2 Action) (Payoff, Payoff) {
	score1 := payoffMatrix[action1][action2]
	score2 := payoffMatrix[action2][action1]
	return score1, score2
}

func sumPayoffs(payoffs []Payoff) Payoff {
	total := Payoff(0)

	for _, s := range payoffs {
		total += s
	}

	return total
}
