package tenniskata

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestGetScore(t *testing.T) {
	tests := []struct {
		p1Points int
		p2Points int
		want     string
	}{
		{0, 0, "Love-All"},
		{1, 1, "Fifteen-All"},
		{2, 2, "Thirty-All"},
		{3, 3, "Deuce"},
		{4, 4, "Deuce"},
		{1, 0, "Fifteen-Love"},
		{0, 1, "Love-Fifteen"},
		{2, 0, "Thirty-Love"},
		{0, 2, "Love-Thirty"},
		{3, 0, "Forty-Love"},
		{0, 3, "Love-Forty"},
		{2, 1, "Thirty-Fifteen"},
		{1, 2, "Fifteen-Thirty"},
		{3, 1, "Forty-Fifteen"},
		{1, 3, "Fifteen-Forty"},
		{3, 2, "Forty-Thirty"},
		{2, 3, "Thirty-Forty"},
		{4, 3, "Advantage player1"},
		{3, 4, "Advantage player2"},
		{5, 4, "Advantage player1"},
		{4, 5, "Advantage player2"},
		{4, 2, "Win for player1"},
		{2, 4, "Win for player2"},
		{5, 3, "Win for player1"},
		{3, 5, "Win for player2"},
	}

	for _, tt := range tests {
		t.Run(tt.want, func(t *testing.T) {
			game := TennisGame1("player1", "player2")
			for i := 0; i < tt.p1Points; i++ {
				game.WonPoint("player1")
			}
			for i := 0; i < tt.p2Points; i++ {
				game.WonPoint("player2")
			}
			assert.Equal(t, tt.want, game.GetScore())
		})
	}
}
