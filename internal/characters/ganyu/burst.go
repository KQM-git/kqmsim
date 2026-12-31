package ganyu

import (
	"github.com/genshinsim/gcsim/internal/frames"
	"github.com/genshinsim/gcsim/pkg/core/action"
	"github.com/genshinsim/gcsim/pkg/core/attacks"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/combat"
	"github.com/genshinsim/gcsim/pkg/core/glog"
	"github.com/genshinsim/gcsim/pkg/core/info"
	"github.com/genshinsim/gcsim/pkg/core/player/character"
	"github.com/genshinsim/gcsim/pkg/modifier"
)

var burstFrames []int

const (
	burstStart   = 122
	burstMarkKey = "ganyu-burst-mark"
)

func init() {
	burstFrames = frames.InitAbilSlice(125) // Q -> D/J
	burstFrames[action.ActionAttack] = 124  // Q -> N1
	burstFrames[action.ActionAim] = 124     // Q -> CA, assumed
	burstFrames[action.ActionSkill] = 124   // Q -> E
	burstFrames[action.ActionSwap] = 122    // Q -> Swap
}

// temp until the dm file gets updated
func (c *char) EnlightenmentBurstMult() float64 {
	if c.IsSoloCryo() {
		return 6.02
	}
	return 1
}

func (c *char) Burst(p map[string]int) (action.Info, error) {
	ai := info.AttackInfo{
		ActorIndex: c.Index(),
		Abil:       "Celestial Shower",
		AttackTag:  attacks.AttackTagElementalBurst,
		ICDTag:     attacks.ICDTagElementalBurst,
		ICDGroup:   attacks.ICDGroupDefault,
		StrikeType: attacks.StrikeTypeDefault,
		Element:    attributes.Cryo,
		Durability: 25,
		Mult:       shower[c.TalentLvlBurst()] * c.EnlightenmentBurstMult(),
	}
	snap := c.Snapshot(&ai)

	c.Core.Status.Add("ganyuburst", 15*60+burstStart)

	burstArea := combat.NewCircleHitOnTarget(c.Core.Combat.Player(), nil, 10)
	// a4 related
	burstBonus := make([]float64, attributes.EndStatType)
	// tick every 0.3s from burstStart
	for i := 0; i < 15*60; i += 18 {
		// if 2+ cryo, gain 10 dmg% every 3 seconds
		increase := i%180 == 0

		c.Core.Tasks.Add(func() {
			if increase && !c.IsSoloCryo() {
				c.AddAttackMod(character.AttackMod{
					Base: modifier.NewBaseWithHitlag("ganyu-field-2+-cryo", 180),
					Amount: func(atk *info.AttackEvent, _ info.Target) []float64 {
						if atk.Info.AttackTag != attacks.AttackTagElementalBurst {
							return nil
						}
						burstBonus[attributes.DmgP] = 0.1 * float64(i/180)
						return burstBonus
					},
				})
			}
			// burst tick
			enemy := c.Core.Combat.RandomEnemyWithinArea(
				burstArea,
				func(e info.Enemy) bool {
					return !e.StatusIsActive(burstMarkKey)
				},
			)

			var pos info.Point
			if enemy != nil {
				pos = enemy.Pos()
			} else {
				pos = info.CalcRandomPointFromCenter(burstArea.Shape.Pos(), 0.5, 9.5, c.Core.Rand)
			}

			if !c.IsSoloCryo() {
				if enemy != nil {
					enemy.AddStatus(burstMarkKey, 1.45*60, true) // same enemy can't be targeted again for 1.45s
				}
				// deal dmg after a certain delay
				c.Core.QueueAttackWithSnap(ai, snap, combat.NewCircleHitOnTarget(pos, nil, 2.5), 8)
			} else if i == 60*3 || i == 60*7.5 || i == 60*12 {
				c.Core.QueueAttackWithSnap(ai, snap, combat.NewCircleHitOnTarget(pos, nil, 2.5), 8)
			}

			// A4:
			// Celestial Shower grants a 20% Cryo DMG Bonus to active party members in the AoE.
			a4CryoBuff := make([]float64, attributes.EndStatType)
			a4CryoBuff[attributes.CryoP] = 0.2
			if c.Base.Ascension >= 4 && c.Core.Combat.Player().IsWithinArea(burstArea) {
				active := c.Core.Player.ActiveChar()
				active.AddStatMod(character.StatMod{
					Base:         modifier.NewBaseWithHitlag("ganyu-field", 60),
					AffectedStat: attributes.CryoP,
					Amount: func() []float64 {
						a4CryoBuff[attributes.CryoP] = 0.2
						return a4CryoBuff
					},
				})

				for _, char := range c.Core.Player.Chars() {
					if c.Enlightened != character.EnlightenedNone {
						a4EnlightenedBuff := make([]float64, attributes.EndStatType)
						a4EnlightenedBuff[attributes.DmgP] = 0.2
						char.AddStatMod(character.StatMod{
							Base:         modifier.NewBaseWithHitlag("ganyu-field-enlightenment", 60),
							AffectedStat: attributes.DmgP,
							Amount: func() []float64 {
								a4EnlightenedBuff[attributes.DmgP] = 0.2
								return a4EnlightenedBuff
							},
						})
					}
				}
			}

			enemies := c.Core.Combat.EnemiesWithinArea(burstArea, nil)

			// c1 frostflake bonus
			if c.Base.Cons >= 1 {
				for _, e := range enemies {
					e.AddStatus(c1BurstKey, 18, true)
				}
			}
			// c4 debuff tick
			if c.Base.Cons >= 4 {
				// increase stacks every 3s but apply c4 status on every tick
				// c4 lingers for 3s
				for _, e := range enemies {
					e.AddStatus(c4Key, c4Dur, true)
					if increase {
						c4Stacks := min(e.GetTag(c4Key)+1, 4)
						e.SetTag(c4Key, c4Stacks)
						c.Core.Log.NewEvent(c4Key+" tick on enemy", glog.LogCharacterEvent, c.Index()).
							Write("stacks", c4Stacks).
							Write("enemy key", e.Key())
					}
				}
			}
		}, i+burstStart)
	}

	// add cooldown to sim
	c.SetCD(action.ActionBurst, 15*60)
	// use up energy
	c.ConsumeEnergy(3)

	return action.Info{
		Frames:          frames.NewAbilFunc(burstFrames),
		AnimationLength: burstFrames[action.InvalidAction],
		CanQueueAfter:   burstFrames[action.ActionSwap], // earliest cancel
		State:           action.BurstState,
	}, nil
}
