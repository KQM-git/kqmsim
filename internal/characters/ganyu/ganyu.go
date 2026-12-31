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
	"github.com/genshinsim/gcsim/pkg/modifier"
)

func init() {
	hacks.RegisterNOSpecialChar(keys.Ganyu)
}

type char struct {
	*tmpl.Character
	a1Expiry                   int
	sagefrostCodexMaxStack     int
	sagefrostCodexCurrentStack int
	lotusSrc                   int
	lotusConsumedSrc           int
	hasAccord                  bool
	isEnlightened              bool
}

func NewChar(s *core.Core, w *character.CharWrapper, p info.CharacterProfile) error {
	c := char{}
	c.Character = tmpl.NewWithWrapper(s, w)

	c.EnergyMax = 60
	c.NormalHitNum = normalHitNum
	c.BurstCon = 3
	c.SkillCon = 5

	c.a1Expiry = -1

	enlightened, ok := p.Params["enlightened"]
	if !ok {
		// default enlightened is enabled
		enlightened = 1
	}

	if enlightened != 0 {
		c.Enlightened = character.EnlightenedYang
	}

	c.SetNumCharges(action.ActionSkill, 1)

	if c.Base.Cons >= 2 {
		c.SetNumCharges(action.ActionSkill, c.Charges(action.ActionSkill)+1)
		c.sagefrostCodexMaxStack++
	}

	c.lotusSrc = -1
	c.lotusConsumedSrc = -1

	w.Character = &c

	return nil
}

func (c *char) Init() error {
	c.enlightenedInit()

	if c.Base.Cons >= 1 {
		c.c1dmgbonus()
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

	return cryoCount <= 1
}

func (c *char) enlightenedInit() {
	if c.Enlightened != character.EnlightenedYang {
		return
	}

	c.isEnlightened = true

	c.hasAccord = c.Core.Player.HasAccord()
	if !c.hasAccord {
		return
	}

	m := make([]float64, attributes.EndStatType)
	m[attributes.CD] = 0.4
	c.AddStatMod(character.StatMod{
		Base:         modifier.NewBase("Ganyu Grand Accord", -1),
		AffectedStat: attributes.CD,
		Amount: func() []float64 {
			if c.Core.Status.Duration(keys.GrandAccordKey) == 0 {
				return nil
			}
			return m
		},
	})

	c.sagefrostCodexMaxStack += 2
	c.SetNumCharges(action.ActionSkill, c.Charges(action.ActionSkill)+1)
}
