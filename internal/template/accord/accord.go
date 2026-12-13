package accord

import (
	"github.com/genshinsim/gcsim/pkg/core"
	"github.com/genshinsim/gcsim/pkg/core/event"
	"github.com/genshinsim/gcsim/pkg/core/glog"
	"github.com/genshinsim/gcsim/pkg/core/info"
)

const (
	markKey   = "accord-mark"
	StatusKey = "grand-accord"
	icdKey    = "grand-accord-icd"
)

func opposite(a, b info.YinYangType) bool {
	yin, yang := info.YinYangProfoundYin, info.YinYangRadiantYang
	return (a&yin != 0 && b&yang != 0) || (a&yang != 0 && b&yin != 0)
}

func Init(c *core.Core) {
	hook := func(args ...any) {
		active := c.Player.Active()
		chars := c.Player.Chars()
		caster := chars[active]
		if caster.YinYangType&(info.YinYangProfoundYin|info.YinYangRadiantYang) == 0 {
			return
		}

		caster.AddStatus(markKey, 7*60, false)

		if c.Status.Duration(icdKey) > 0 {
			return
		}
		for i, other := range chars {
			if i == active || !other.StatusIsActive(markKey) {
				continue
			}
			if opposite(caster.YinYangType, other.YinYangType) {
				c.Status.Add(StatusKey, 30*60)
				c.Status.Add(icdKey, 18*60)
				c.Log.NewEvent("grand accord triggered", glog.LogCharacterEvent, active)
				break
			}
		}
	}

	c.Events.Subscribe(event.OnSkill, hook, "accord-skill")
	c.Events.Subscribe(event.OnBurst, hook, "accord-burst")
}
