//go:build !linux

package rstguard

import (
	E "github.com/sagernet/sing/common/exceptions"
)

func installRule(Rule) error {
	return E.New("fake_tcp is only supported on Linux and Android")
}

func ruleInstalled(Rule) (bool, error) {
	return false, nil
}

func removeRule(Rule) error {
	return nil
}

func describeRule(Rule) string {
	return ""
}
