package tenniskata

type TennisGame interface {
	WonPoint(playerName string)
	GetScore() string
}

type tennisGame1 struct {
	m_score1    int
	m_score2    int
	player1Name string
	player2Name string
}

func TennisGame1(player1Name string, player2Name string) TennisGame {
	game := &tennisGame1{
		player1Name: player1Name,
		player2Name: player2Name}
	return game
}

func (game *tennisGame1) WonPoint(playerName string) {
	if playerName == game.player1Name {
		game.m_score1++
	} else {
		game.m_score2++
	}
}

type Score interface {
	GetScore() string
}

type score struct {
	score1 int
	score2 int
}

func NewScore(score1, score2 int) Score {
	if score1 == score2 {
		return &EqualScore{&score{score1, score2}}
	}
	if score1 >= 4 || score2 >= 4 {
		return &EndGameScore{&score{score1, score2}}
	}
	return &RunningGameScore{&score{score1, score2}}
}

type EqualScore struct {
	*score
}

func (e *EqualScore) GetScore() string {
	if e.score1 >= 4 {
		return "Deuce"
	}
	return []string{"Love-All", "Fifteen-All", "Thirty-All", "Deuce"}[e.score1]
}

type EndGameScore struct {
	*score
}

func (e *EndGameScore) GetScore() string {
	minusResult := e.score1 - e.score2
	score := ""
	if minusResult == 1 {
		score = "Advantage player1"
	} else if minusResult == -1 {
		score = "Advantage player2"
	} else if minusResult >= 2 {
		score = "Win for player1"
	} else {
		score = "Win for player2"
	}
	return score
}

type RunningGameScore struct {
	*score
}

func (r *RunningGameScore) GetScore() string {
	scores := []string{"Love", "Fifteen", "Thirty", "Forty"}
	return scores[r.score1] + "-" + scores[r.score2]
}

func (game *tennisGame1) GetScore() string {
	score := NewScore(game.m_score1, game.m_score2)
	return score.GetScore()
}
