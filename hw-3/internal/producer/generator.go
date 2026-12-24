package producer

import (
	"math/rand/v2"
	"time"

	"github.com/google/uuid"

	"ddia/hw3/internal/models"
)

type user struct {
	id  string
	seq int64
}

type Generator struct {
	users [10]user
	rnd   *rand.Rand
}

func NewGenerator(podID string, seed uint64) *Generator {
	g := &Generator{rnd: rand.New(rand.NewPCG(seed, seed^0x9e3779b97f4a7c15))}
	for i := range g.users {
		g.users[i].id = podID + "-" + uuid.NewString()
	}

	return g
}

func (g *Generator) Next() models.Event {
	u := &g.users[g.rnd.IntN(len(g.users))]
	u.seq++
	types := [...]string{"page_view", "add_to_cart", "purchase"}

	return models.Event{
		EventID:    uuid.NewString(),
		UserID:     u.id,
		Type:       types[g.rnd.IntN(len(types))],
		Seq:        u.seq,
		ProducedAt: time.Now().UTC(),
		Payload: models.Payload{
			ProductID: g.rnd.IntN(1000) + 1,
			Poison:    g.rnd.Float64() < 0.02,
		},
	}
}
