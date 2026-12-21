//go:build linux

package rstguard

import (
	"strings"
	"testing"

	"github.com/sagernet/nftables/expr"

	"github.com/stretchr/testify/require"
	"golang.org/x/sys/unix"
)

func TestRuleValidation(t *testing.T) {
	require.Error(t, Rule{}.validate())
	require.Error(t, Rule{Tag: "tag"}.validate())
	require.Error(t, Rule{Tag: "tag", PortMin: 200, PortMax: 100}.validate())
	require.NoError(t, Rule{Tag: "tag", PortMin: 20000, PortMax: 20999}.validate())
	require.NoError(t, Rule{Tag: "tag", PortMin: 443, PortMax: 443}.validate())
}

func TestIptablesRuleArgs(t *testing.T) {
	rule := Rule{Tag: "out-udpx", PortMin: 20000, PortMax: 20999}
	args := iptablesRuleArgs(rule, "-I")
	require.Equal(t, []string{
		"-t", "raw", "-I", "OUTPUT",
		"-p", "tcp", "--sport", "20000:20999",
		"--tcp-flags", "RST", "RST",
		"-m", "comment", "--comment", "sing-box-udpx-out-udpx",
		"-j", "DROP",
	}, args)
	single := Rule{Tag: "in-udpx", PortMin: 443, PortMax: 443}
	require.Contains(t, iptablesRuleArgs(single, "-C"), "443")
	require.NotContains(t, iptablesRuleArgs(single, "-C"), "443:443")
}

func TestNftTableName(t *testing.T) {
	name := nftTableName("in-udpx/tag with spaces")
	require.True(t, strings.HasPrefix(name, nftTablePrefix))
	require.LessOrEqual(t, len(name), 64)
	require.NotContains(t, name, ":")
	require.NotContains(t, name, "/")
	require.NotContains(t, name, " ")
	require.Equal(t, name, nftTableName("in-udpx/tag with spaces"))
	require.NotEqual(t, name, nftTableName("in-udpx/tag with spaces2"))
}

func TestNftRuleExprs(t *testing.T) {
	rule := Rule{Tag: "out", PortMin: 20000, PortMax: 20999}
	for _, family := range []byte{unix.NFPROTO_IPV4, unix.NFPROTO_IPV6} {
		exprs := nftRuleExprs(rule, family)
		require.NotEmpty(t, exprs)
		require.Len(t, exprs, 12)
		cmp, isCmp := exprs[1].(*expr.Cmp)
		require.True(t, isCmp)
		require.Equal(t, []byte{family}, cmp.Data)
	}
	require.Equal(t, []string{"iptables", "ip6tables"}, iptablesBinaries)
}
