package rstguard

import (
	"strconv"
	"sync"

	E "github.com/sagernet/sing/common/exceptions"
)

// Rule drops kernel-generated TCP RST segments whose source port is in
// [PortMin, PortMax]. Both ends install the rule before any connection starts:
// the client uses its fake source port range, the server uses its listen port.
type Rule struct {
	Tag     string
	PortMin uint16
	PortMax uint16
}

type Guard struct {
	rule      Rule
	mu        sync.Mutex
	installed bool
	closeOnce sync.Once
}

func (r Rule) validate() error {
	if r.Tag == "" {
		return E.New("missing tag")
	}
	if r.PortMin == 0 || r.PortMax == 0 || r.PortMin > r.PortMax {
		return E.New("invalid port range ", r.PortMin, "-", r.PortMax)
	}
	return nil
}

func Install(rule Rule) (*Guard, error) {
	if err := rule.validate(); err != nil {
		return nil, err
	}
	guard := &Guard{rule: rule}
	err := guard.install()
	if err != nil {
		return nil, err
	}
	guard.installed = true
	return guard, nil
}

func (g *Guard) install() error {
	g.mu.Lock()
	defer g.mu.Unlock()
	err := installRule(g.rule)
	if err != nil {
		return err
	}
	g.installed = true
	return nil
}

// Ensure reinstalls the rule if it disappeared (for example after the system
// rebuilt firewall tables on a network change).
func (g *Guard) Ensure() error {
	if g == nil {
		return nil
	}
	g.mu.Lock()
	defer g.mu.Unlock()
	installed, err := ruleInstalled(g.rule)
	if err != nil {
		return err
	}
	if installed {
		return nil
	}
	err = installRule(g.rule)
	if err != nil {
		return err
	}
	g.installed = true
	return nil
}

func (g *Guard) Close() error {
	if g == nil {
		return nil
	}
	var closeErr error
	g.closeOnce.Do(func() {
		g.mu.Lock()
		defer g.mu.Unlock()
		if !g.installed {
			return
		}
		closeErr = removeRule(g.rule)
		g.installed = false
	})
	return closeErr
}

func (g *Guard) Describe() string {
	if g == nil {
		return ""
	}
	return describeRule(g.rule)
}

func portSpec(rule Rule) string {
	if rule.PortMin == rule.PortMax {
		return strconv.Itoa(int(rule.PortMin))
	}
	return strconv.Itoa(int(rule.PortMin)) + ":" + strconv.Itoa(int(rule.PortMax))
}
