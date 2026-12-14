package ganyu

import (
	tmpl "github.com/genshinsim/gcsim/internal/template/character"
	"github.com/genshinsim/gcsim/pkg/core"
	"github.com/genshinsim/gcsim/pkg/core/action"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/hacks"
	"github.com/genshinsim/gcsim/pkg/core/info"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/core/player/character"
)

func init() {
	hacks.RegisterNOSpecialChar(keys.Ganyu)
}

type char struct {
	*tmpl.Character
	a1Expiry int
	sagefrostCodexMaxStack int
	sagefrostCodexCurrentStack int
}

func NewChar(s *core.Core, w *character.CharWrapper, _ info.CharacterProfile) error {
	c := char{}
	c.Character = tmpl.NewWithWrapper(s, w)

	c.EnergyMax = 60
	c.NormalHitNum = normalHitNum
	c.BurstCon = 3
	c.SkillCon = 5

	c.a1Expiry = -1

	charges := 0


	if c.IsEnlightened && c.HasYinAndYang {
		charges += 1
		c.SagefrostCodexMaxStack = 2;
	}

	if c.Base.Cons >= 2 {
		charges += 1
		c.SagefrostCodexMaxStack += 1;
	}

	c.SetNumCharges(action.ActionSkill, charges)

	w.Character = &c

	return nil
}

func (c *char) Init() error {
	if c.Base.Cons >= 1 {
		c.c1()
	}
	if c.Base.Cons >= 4 {
		c.c4()
	}
	return nil
}

func (c *char) AnimationStartDelay(k info.AnimationDelayKey) int {
	if k == info.AnimationXingqiuN0StartDelay {
		return 10
	}
	return c.Character.AnimationStartDelay(k)
}

func (c *char) IsSoloCryo() bool {
	cryoCount := 0
	for _, char := range c.Core.Player.Chars() {
		if char.Base.Element == attributes.Cryo {
			cryoCount++
		}
	}

	if cryoCount > 1 {
		return false
	} 

	return true
}

ga := make([]float64, attributes.EndStatType)
	ga[attributes.CD] = 0.4
	c.AddStatMod(character.StatMod{
		Base:         modifier.NewBase("ganyu-grand-accord", -1),
		AffectedStat: attributes.CD,
		Amount: func() []float64 {
			if c.Core.Status.Duration(accord.StatusKey) > 0 {
				return ga
			}
			return nil
		},
	})
