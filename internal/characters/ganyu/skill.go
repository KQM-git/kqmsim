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
	ganyuSkillkey = "ganyu-skill"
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
		c.sagefrostCodexCurrentStack = c.sagefrostCodexCurrentStack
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
	ap := combat.NewCircleHitOnTarget(c.Core.Combat.Player(), nil, 4)
	// flower damage immediately
	c.Core.QueueAttackWithSnap(ai, snap, ap, 13, c.makeParticleCB())
	// flower explosion is after 6 seconds
	c.Core.QueueAttackWithSnap(ai, snap, ap, 373, c.makeParticleCB())

	c.Core.Status.Add(ganyuSkillkey, 60*6)

	if c.IsEnlightened && c.HasYinAndYang{
		if !c.IsSoloCryo(){
			c.addSagefrostCodexStack()
		}
	}

	if c.Base.Cons >= 2{
		c.Core.Status.Add(c2Skillkey, 60*10)
	}


	if c.StatusIsActive(c2Skillkey){
		m := make([]float64, attributes.EndStatType)
		m[attributes.ATKP] = 0.5
		c.AddStatMod(character.StatMod{
			Base:         modifier.NewBase("ganyu-c2-discernment", -1),
			Amount: func() []float64 {
				return m
			}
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
