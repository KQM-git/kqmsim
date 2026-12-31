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

const (
	ganyuSkillkey          = "ganyu-skill"
	ganyuSagefrostCodexkey = "ganyu-sagefrost-codex"
)

var skillFrames []int

func init() {
	skillFrames = frames.InitAbilSlice(28)
	skillFrames[action.ActionSwap] = 27
}

func (c *char) addSagefrostCodexStack() {
	previous := c.sagefrostCodexCurrentStack
	c.sagefrostCodexCurrentStack++
	// Assuming an absurdly long duration
	if c.sagefrostCodexCurrentStack > c.sagefrostCodexMaxStack {
		c.sagefrostCodexCurrentStack = c.sagefrostCodexMaxStack
		return
	}
	c.AddStatus(ganyuSagefrostCodexkey, 60*1800, true)
	c.Core.Log.NewEvent("adding a Sagefrost Codex stack", glog.LogCharacterEvent, c.Index()).
		Write("previous", previous).
		Write("new", c.sagefrostCodexCurrentStack)
}

func (c *char) Skill(p map[string]int) (action.Info, error) {
	ai := info.AttackInfo{
		ActorIndex: c.Index(),
		Abil:       "Ice Lotus",
		AttackTag:  attacks.AttackTagElementalArt,
		ICDTag:     attacks.ICDTagNone,
		ICDGroup:   attacks.ICDGroupDefault,
		StrikeType: attacks.StrikeTypeDefault,
		Element:    attributes.Cryo,
		Durability: 25,
		Mult:       lotus[c.TalentLvlSkill()],
	}

	snap := c.Snapshot(&ai)
	// flower damage immediately
	ap := combat.NewCircleHitOnTarget(c.Core.Combat.Player(), nil, 4)
	c.Core.QueueAttackWithSnap(ai, snap, ap, 13, c.makeParticleCB())

	// ice lotus natural explosion
	src := c.Core.F
	c.lotusSrc = src
	c.Core.Tasks.Add(func() {
		if c.lotusConsumedSrc == src {
			return
		}
		c.Core.QueueAttackWithSnap(ai, snap, ap, 0, c.makeParticleCB())
	}, 373)

	c.Core.Status.Add(ganyuSkillkey, 373)

	if c.hasAccord {
		if !c.IsSoloCryo() {
			c.addSagefrostCodexStack()
		}
	}

	if c.Base.Cons >= 2 {
		c.Core.Status.Add(c2Skillkey, 60*10)
		m := make([]float64, attributes.EndStatType)
		m[attributes.ATKP] = 0.5
		c.AddStatMod(character.StatMod{
			Base: modifier.NewBase("ganyu-c2-discernment", 600),
			Amount: func() []float64 {
				return m
			},
		})
	}

	if c.Base.Cons == 6 {
		c.Core.Status.Add(c6Key, 1800)
	}

	c.SetCDWithDelay(action.ActionSkill, 600, 10)

	return action.Info{
		Frames:          frames.NewAbilFunc(skillFrames),
		AnimationLength: skillFrames[action.InvalidAction],
		CanQueueAfter:   skillFrames[action.ActionSwap], // earliest cancel
		State:           action.SkillState,
	}, nil
}

func (c *char) makeParticleCB() info.AttackCBFunc {
	done := false
	return func(a info.AttackCB) {
		if a.Target.Type() != info.TargettableEnemy {
			return
		}
		if done {
			return
		}
		done = true
		c.Core.QueueParticle(c.Base.Key.String(), 2, attributes.Cryo, c.ParticleDelay)
	}
}

// Enlightenment: as solo Cryo, an aimed shot consumes the active Ice Lotus,
// cancelling its explosion and generating 2 particles immediately.
func (c *char) consumeLotus() {
	if !c.hasAccord || !c.IsSoloCryo() {
		return
	}
	if c.lotusSrc < 0 || c.lotusConsumedSrc == c.lotusSrc {
		return
	}
	if c.Core.F >= c.lotusSrc+373 {
		return
	}
	c.lotusConsumedSrc = c.lotusSrc
	c.Core.Status.Delete(ganyuSkillkey)
	c.Core.QueueParticle(c.Base.Key.String(), 2, attributes.Cryo, 0)
	c.Core.Log.NewEvent("ice lotus consumed by aimed shot", glog.LogCharacterEvent, c.Index())
}
