package keqing

import (
	"github.com/genshinsim/gcsim/pkg/core/attacks"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/combat"
	"github.com/genshinsim/gcsim/pkg/core/info"
	"github.com/genshinsim/gcsim/pkg/core/player/character"
	"github.com/genshinsim/gcsim/pkg/enemy"
	"github.com/genshinsim/gcsim/pkg/modifier"
)

// After recasting Stellar Restoration while a Lightning Stiletto is present, Keqing's weapon gains an Electro Infusion for 5s.
func (c *char) a1() {
	if c.Base.Ascension < 1 {
		return
	}
	// starts on E Recast start
	// should actually be 5.6s
	// should barely cover EE N1 Q N1 E 2N1C / 5N1C N1
	// very susceptible to break
	dur := 5*60 + 20
	c.AddStatus("keqinginfuse", dur, true)
	c.Core.Player.AddWeaponInfuse(
		c.Index(),
		"keqing-a1",
		attributes.Electro,
		dur,
		true,
		attacks.AttackTagNormal, attacks.AttackTagExtra, attacks.AttackTagPlunge,
	)
}

// When casting Starward Sword, Keqing's CRIT Rate is increased by 15%, EM by 80, and her Energy Recharge is increased by 15%. This effect lasts for 8s.
func (c *char) a4() {
	if c.Base.Ascension < 4 {
		return
	}
	c.AddStatMod(character.StatMod{
		Base:         modifier.NewBaseWithHitlag("keqing-a4", 480),
		AffectedStat: attributes.NoStat,
		Amount: func() []float64 {
			return c.a4buff
		},
	})
}

func (c *char) enlightenedInit() {
	if c.Enlightened != character.EnlightenedYang {
		return
	}

	c.hasAccord = c.Core.Player.HasAccord()
	if !c.hasAccord {
		return
	}
}

func (c *char) SublimeStarslash(remove int) info.AttackCBFunc {
	return func(a info.AttackCB) {
		e, ok := a.Target.(*enemy.Enemy)
		if !ok {
			return
		}
		if e.Type() != info.TargettableEnemy {
			return
		}
		if e.StatusIsActive(thunderbrandKey) {
			ai := info.AttackInfo{
				ActorIndex: c.Index(),
				Abil:       "Sublime Starslash",
				AttackTag:  attacks.AttackTagNone,
				ICDTag:     attacks.ICDTagNone,
				ICDGroup:   attacks.ICDGroupDefault,
				StrikeType: attacks.StrikeTypeDefault,
				Element:    attributes.Electro,
				Durability: 25,
				Mult:       2.8,
			}
			c.Core.QueueAttack(ai, combat.NewSingleTargetHit(e.Key()), 0, 0)
			if remove == 1 {
				e.DeleteStatus(thunderbrandKey)
			}
		} else if !e.StatusIsActive(thunderbrandKey) {
			if remove != 1 {
				e.AddStatus(thunderbrandKey, 600, true)
				c.c1()
			}
		}
	}
}

func (c *char) EnlightenmentNACAMult() float64 {
	if c.hasAccord {
		return 1.15
	}
	return 1
}

func (c *char) EnlightenmentSkillBurstMult() float64 {
	if c.hasAccord {
		return 1.25
	}
	return 1
}
