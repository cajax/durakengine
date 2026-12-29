package game

import (
	"slices"
	"testing"

	"github.com/cajax/durakengine/pkg/game"
)

func expectAwaiting(t *testing.T, g *game.Game, want ...*game.Player) {
	t.Helper()
	seq := g.GetSequence()
	if got := g.Awaiting(); !slices.Equal(got, want) {
		t.Fatalf("Awaiting() = %v, want %v", got, want)
	}
	if g.GetSequence() != seq {
		t.Fatal("Awaiting advanced the game sequence")
	}
}

func TestAwaitingOutsidePlay(t *testing.T) {
	// A restored game may still have turn roles even when it is not in progress.
	players := []*game.Player{
		game.NewPlayer("1", false, false, false, "Attacker", nil, false, true),
		game.NewPlayer("2", false, false, false, "Defender", nil, true, false),
	}
	for _, state := range []struct{ started, over bool }{{false, false}, {true, true}} {
		g := game.NewGame(&game.Deck{}, players, nil, state.started, state.over, game.Table{}, nil)
		expectAwaiting(t, g)
	}
}

func TestAwaitingWithoutAnAttacker(t *testing.T) {
	g := game.NewGame(&game.Deck{}, nil, nil, true, false, game.Table{}, nil)
	expectAwaiting(t, g)
}

func TestAwaitingExcludesOptionalThrowIns(t *testing.T) {
	g, p := newTestGame(map[string]game.Option{game.OptionThrowIn: {Value: "1"}},
		[]*game.Card{card(game.Six, game.Clubs)},
		[]*game.Card{card(game.Seven, game.Clubs), card(game.Seven, game.Spades), card(game.Ace, game.Clubs)},
		[]*game.Card{card(game.Six, game.Spades), card(game.Seven, game.Diamonds)},
	)
	expectAwaiting(t, g, p[0])
	mustSucceed(t, g.Attack(p[0], p[0].GetCards()))
	expectAwaiting(t, g, p[1])
	mustSucceed(t, g.Attack(p[2], []*game.Card{card(game.Six, game.Spades)}))
	mustSucceed(t, g.Defend(p[1], 0, card(game.Seven, game.Clubs)))
	expectAwaiting(t, g, p[1])
	mustSucceed(t, g.Defend(p[1], 1, card(game.Seven, game.Spades)))

	// The neighbor can still throw in, but only the main attacker can end the attack.
	expectAwaiting(t, g, p[0])
	mustSucceed(t, g.EndAttack(p[0]))
	expectAwaiting(t, g, p[1])
}

func TestAwaitingFollowsRedirectAndPickup(t *testing.T) {
	g, p := newTestGame(withRedirect,
		[]*game.Card{card(game.Six, game.Clubs), card(game.Eight, game.Clubs)},
		[]*game.Card{card(game.Six, game.Spades), card(game.Nine, game.Clubs)},
		[]*game.Card{card(game.Seven, game.Clubs), card(game.Seven, game.Spades)},
	)
	mustSucceed(t, g.Attack(p[0], []*game.Card{card(game.Six, game.Clubs)}))
	mustSucceed(t, g.Redirect(p[1], []*game.Card{card(game.Six, game.Spades)}))
	expectAwaiting(t, g, p[2])
	mustSucceed(t, g.Pickup(p[2]))
	expectAwaiting(t, g, p[0])
}
