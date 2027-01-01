package review

import (
	"cmp"

	"github.com/Salahovich/strizer/internal/model"
)

// cost is what a line says about the use of the account.
type cost struct {
	// id is the answer that it is about. Some agents say it again with every part of an answer.
	id string
	// all is true when it is about everything until now.
	all            bool
	model          string
	tokens, reused int64
}

// bill adds up what a review has cost.
type bill struct {
	tell  func(model.Spent)
	spent model.Spent
	by    map[string]cost
}

func (b *bill) add(c cost) {
	before := b.spent.Tokens + b.spent.Reused
	prevModel := b.spent.Model
	b.spent.Model = cmp.Or(c.model, b.spent.Model)
	switch {
	case c.tokens+c.reused == 0:
	case c.all:
		b.spent.Tokens, b.spent.Reused = c.tokens, c.reused
	default:
		if b.by == nil {
			b.by = map[string]cost{}
		}
		if c.id != "" {
			b.spent.Tokens -= b.by[c.id].tokens
			b.spent.Reused -= b.by[c.id].reused
			b.by[c.id] = c
		}
		b.spent.Tokens += c.tokens
		b.spent.Reused += c.reused
	}
	if b.tell != nil && (before != b.spent.Tokens+b.spent.Reused || prevModel != b.spent.Model) {
		b.tell(b.spent)
	}
}
