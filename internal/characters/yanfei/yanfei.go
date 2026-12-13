package yanfei

import (
	"github.com/genshinsim/gcsim/internal/template/accord"
	tmpl "github.com/genshinsim/gcsim/internal/template/character"
	"github.com/genshinsim/gcsim/pkg/core"
	"github.com/genshinsim/gcsim/pkg/core/action"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/event"
	"github.com/genshinsim/gcsim/pkg/core/info"
	"github.com/genshinsim/gcsim/pkg/core/player/character"
	"github.com/genshinsim/gcsim/pkg/modifier"
)

type char struct {
	*tmpl.Character
	maxTags           int
	sealStamReduction float64
	sealCount         int
	burstBuff         []float64
	a1Buff            []float64
	chargeMult 		  float64
	chargeSeals 	  int
}

func NewChar(s *core.Core, w *character.CharWrapper, _ info.CharacterProfile) error {
	c := char{}
	c.Character = tmpl.NewWithWrapper(s, w)

	c.EnergyMax = 80
	c.BurstCon = 5
	c.SkillCon = 3
	c.NormalHitNum = normalHitNum

	c.maxTags = 3
	if c.Base.Cons >= 6 {
		c.maxTags = 4
	}

	c.sealStamReduction = 0.15
	if c.Base.Cons >= 1 {
		c.sealStamReduction = 0.25
	}

	// c.IsEnlightened = true
	c.YinYangType = info.YinYangRadiantYang
	accord.Init(s)

	w.Character = &c

	return nil
}

func (c *char) Init() error {
	c.a1Buff = make([]float64, attributes.EndStatType)
	c.burstBuff = make([]float64, attributes.EndStatType)
	c.burstBuff[attributes.DmgP] = burstBonus[c.TalentLvlBurst()]
	c.onExitField()
	if c.Base.Cons >= 2 {
		c.c2()
	}
	c.chargeMult = 1
	if c.Core.Player.HasYinAndYang() {
		c.chargeMult = 2.4
	}

	ga := make([]float64, attributes.EndStatType)
	ga[attributes.PyroP] = 0.3
	c.AddStatMod(character.StatMod{
		Base:         modifier.NewBase("yanfei-grand-accord", -1),
		AffectedStat: attributes.PyroP,
		Amount: func() []float64 {
			if c.Core.Status.Duration(accord.StatusKey) > 0 {
				return ga
			}
			return nil
		},
	})

	sv := make([]float64, attributes.EndStatType)
	sv[attributes.PyroP] = 0.2
	c.AddAttackMod(character.AttackMod{
		Base: modifier.NewBase("yanfei-sealed-verdict", -1),
		Amount: func(atk *info.AttackEvent, t info.Target) []float64 {
			if atk.Info.Abil != sealedVerdictAbil {
				return nil
			}
			return sv
		},
	})

	cr := make([]float64, attributes.EndStatType)
	c.AddAttackMod(character.AttackMod{
		Base: modifier.NewBase("yanfei-seal-crit", -1),
		Amount: func(atk *info.AttackEvent, t info.Target) []float64 {
			if atk.Info.ActorIndex != c.Index() {
				return nil
			}
			if atk.Info.Abil != "Charge Attack" && atk.Info.Abil != sealedVerdictAbil {
				return nil
			}
			cr[attributes.CR] = 0.05 * float64(c.chargeSeals)
			return cr
		},
	})

	return nil
}

func (c *char) ActionStam(a action.Action, p map[string]int) float64 {
	if a == action.ActionCharge {
		if !c.StatusIsActive(sealBuffKey) {
			c.sealCount = 0
		}
		return 50 * (1 - c.sealStamReduction*float64(c.sealCount))
	}
	return c.Character.ActionStam(a, p)
}

// Hook that clears yanfei burst status and seals when she leaves the field
func (c *char) onExitField() {
	c.Core.Events.Subscribe(event.OnCharacterSwap, func(_ ...any) {
		c.sealCount = 0
		c.DeleteStatus(sealBuffKey)
		c.Core.Status.Delete("yanfeiburst")
	}, "yanfei-exit")
}

func (c *char) Condition(fields []string) (any, error) {
	switch fields[0] {
	case "seal-count":
		return c.sealCount, nil
	default:
		return c.Character.Condition(fields)
	}
}

func (c *char) AnimationStartDelay(k info.AnimationDelayKey) int {
	if k == info.AnimationXingqiuN0StartDelay {
		return 4
	}
	return c.Character.AnimationStartDelay(k)
}

func (c *char) addSeal() {
	if !c.StatusIsActive(sealBuffKey) {
		c.sealCount = 0 // old seals expired
	}
	gain := 1
	if c.sealCount == 0 {
		gain = 2
	}
	c.sealCount = min(c.sealCount+gain, c.maxTags)
	c.AddStatus(sealBuffKey, 600, true)
}
