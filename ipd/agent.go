package ipd 

// -- PUBLIC API --

// Action Denotes an action in the game which an agent may take.
type Action int

const (
	ActionCooperate Action = iota
	ActionDefect
)

// Payoff The payoff an agent receives after a round.
type Payoff int

const (
	PayoffTemptation Payoff = 5
	PayoffReward Payoff = 3
	PayoffPunishment Payoff = 1
	PayoffSucker Payoff = 0
)

// Agent Any agent attempting to play the game must implement this interface.
type Agent interface {
	Name() string 
	Play(ctx TurnContext) Action
}

// ActionHistory Provides read-only access to the sequence of actions taken in previous rounds from one agent's perspective.
type ActionHistory interface {
	// At Returns action taken at given round.
	At(round int) Action 
	
	// Len Returns the length of the action history i.e. number of rounds recorded.
	Len() int
}

// TurnContext View of the current match state from the perspective of an agent.
type TurnContext struct {
	CurrentRoundNumber int 
	MyActionHistory ActionHistory
	OpponentActionHistory ActionHistory
}

// GetPayoffMatrix Returns the matrix with values of payoff for your agent each combination of actions that two agents perform. Index it by an Action. Example: payoffMatrix[Cooperate][Defect] returns payoff for your agent if you cooperate and the opponent defects.
func GetPayoffMatrix() [2][2]Payoff {
	return payoffMatrix 
}


// -- PRIVATE --

// payoffMatrix Stores the payoff agent 1 will receive for each possible combination of actions of the two agents.
var payoffMatrix = [2][2]Payoff{
	// Agent 1 Action = Cooperate
	{
		PayoffReward, // Agent 2 Cooperates
		PayoffSucker, // Agent 2 Defects
	},
	// Agent 1 Action = Defect
	{
		PayoffTemptation, // Agent 2 Cooperates
		PayoffPunishment, // Agent 2 Defects
	},
}
