//go:build linux

package rstguard

import (
	"crypto/sha256"
	"encoding/hex"
	"os/exec"
	"strings"
	"sync"

	"github.com/sagernet/nftables"
	"github.com/sagernet/nftables/binaryutil"
	"github.com/sagernet/nftables/expr"
	C "github.com/sagernet/sing-box/constant"
	E "github.com/sagernet/sing/common/exceptions"

	"golang.org/x/sys/unix"
)

const iptablesCommentPrefix = "sing-box-udpx-"

const nftTablePrefix = "sb_udpx_"

var (
	nftablesProbeOnce sync.Once
	nftablesMissing   bool
)

// Android always uses iptables because netd also manages legacy tables and nft
// is commonly unavailable. Elsewhere probe with a dump before a batch request,
// matching the bridge firewall backend.
func useIptables() bool {
	if C.IsAndroid {
		return true
	}
	nftablesProbeOnce.Do(func() {
		nft, err := nftables.New()
		if err != nil {
			nftablesMissing = true
			return
		}
		_, err = nft.ListTablesOfFamily(nftables.TableFamilyINet)
		nftablesMissing = err != nil
	})
	return nftablesMissing
}

func iptablesPath(binary string) string {
	path, err := exec.LookPath(binary)
	if err == nil {
		return path
	}
	if C.IsAndroid {
		return "/system/bin/" + binary
	}
	return binary
}

// iptablesBinaries covers both address families: the raw OUTPUT chain is
// per-family, so IPv4 and IPv6 RSTs need separate rules.
var iptablesBinaries = []string{"iptables", "ip6tables"}

func runIptables(binary string, args ...string) error {
	command := exec.Command(iptablesPath(binary), append([]string{"-w"}, args...)...)
	output, err := command.CombinedOutput()
	if err != nil {
		return E.Cause(err, binary, " ", strings.Join(args, " "), ": ", strings.TrimSpace(string(output)))
	}
	return nil
}

func iptablesRuleArgs(rule Rule, action string) []string {
	return []string{
		"-t", "raw",
		action, "OUTPUT",
		"-p", "tcp",
		"--sport", portSpec(rule),
		"--tcp-flags", "RST", "RST",
		"-m", "comment", "--comment", iptablesComment(rule.Tag),
		"-j", "DROP",
	}
}

func iptablesComment(tag string) string {
	comment := iptablesCommentPrefix + tag
	if len(comment) > 255 {
		comment = comment[:255]
	}
	return comment
}

func iptablesExists(binary string, rule Rule) bool {
	return runIptables(binary, iptablesRuleArgs(rule, "-C")...) == nil
}

func installIptables(rule Rule) error {
	for _, binary := range iptablesBinaries {
		if iptablesExists(binary, rule) {
			continue
		}
		err := runIptables(binary, iptablesRuleArgs(rule, "-I")...)
		if err != nil {
			return err
		}
	}
	return nil
}

func removeIptables(rule Rule) error {
	var errs []error
	for _, binary := range iptablesBinaries {
		for range 8 {
			if !iptablesExists(binary, rule) {
				break
			}
			err := runIptables(binary, iptablesRuleArgs(rule, "-D")...)
			if err != nil {
				errs = append(errs, err)
				break
			}
		}
	}
	return E.Errors(errs...)
}

func nftTableName(tag string) string {
	sum := sha256.Sum256([]byte(tag))
	var builder strings.Builder
	builder.WriteString(nftTablePrefix)
	for _, char := range tag {
		if builder.Len() >= 48 {
			break
		}
		switch {
		case char >= 'a' && char <= 'z', char >= 'A' && char <= 'Z', char >= '0' && char <= '9', char == '_':
			builder.WriteRune(char)
		default:
			builder.WriteByte('_')
		}
	}
	builder.WriteByte('_')
	builder.WriteString(hex.EncodeToString(sum[:4]))
	return builder.String()
}

func nftRuleExprs(rule Rule, family byte) []expr.Any {
	return []expr.Any{
		&expr.Meta{Key: expr.MetaKeyNFPROTO, Register: 1},
		&expr.Cmp{Op: expr.CmpOpEq, Register: 1, Data: []byte{family}},
		&expr.Meta{Key: expr.MetaKeyL4PROTO, Register: 1},
		&expr.Cmp{Op: expr.CmpOpEq, Register: 1, Data: []byte{unix.IPPROTO_TCP}},
		&expr.Payload{DestRegister: 1, Base: expr.PayloadBaseTransportHeader, Offset: 0, Len: 2},
		&expr.Cmp{Op: expr.CmpOpGte, Register: 1, Data: binaryutil.BigEndian.PutUint16(rule.PortMin)},
		&expr.Payload{DestRegister: 1, Base: expr.PayloadBaseTransportHeader, Offset: 0, Len: 2},
		&expr.Cmp{Op: expr.CmpOpLte, Register: 1, Data: binaryutil.BigEndian.PutUint16(rule.PortMax)},
		&expr.Payload{DestRegister: 1, Base: expr.PayloadBaseTransportHeader, Offset: 13, Len: 1},
		&expr.Bitwise{SourceRegister: 1, DestRegister: 1, Len: 1, Mask: []byte{0x04}, Xor: []byte{0x00}},
		&expr.Cmp{Op: expr.CmpOpEq, Register: 1, Data: []byte{0x04}},
		&expr.Verdict{Kind: expr.VerdictDrop},
	}
}

func installNftables(rule Rule) error {
	nft, err := nftables.New()
	if err != nil {
		return err
	}
	tableName := nftTableName(rule.Tag)
	if existing, listErr := nft.ListTableOfFamily(tableName, nftables.TableFamilyINet); listErr == nil && existing != nil {
		nft.DelTable(existing)
		_ = nft.Flush()
		nft, err = nftables.New()
		if err != nil {
			return err
		}
	}
	table := nft.AddTable(&nftables.Table{
		Family: nftables.TableFamilyINet,
		Name:   tableName,
	})
	chain := nft.AddChain(&nftables.Chain{
		Name:     "output",
		Table:    table,
		Type:     nftables.ChainTypeFilter,
		Hooknum:  nftables.ChainHookOutput,
		Priority: nftables.ChainPriorityRaw,
	})
	for _, family := range []byte{unix.NFPROTO_IPV4, unix.NFPROTO_IPV6} {
		nft.AddRule(&nftables.Rule{
			Table: table,
			Chain: chain,
			Exprs: nftRuleExprs(rule, family),
		})
	}
	return nft.Flush()
}

func nftablesExists(rule Rule) bool {
	nft, err := nftables.New()
	if err != nil {
		return false
	}
	table, err := nft.ListTableOfFamily(nftTableName(rule.Tag), nftables.TableFamilyINet)
	return err == nil && table != nil
}

func removeNftables(rule Rule) error {
	nft, err := nftables.New()
	if err != nil {
		return err
	}
	table, err := nft.ListTableOfFamily(nftTableName(rule.Tag), nftables.TableFamilyINet)
	if err != nil || table == nil {
		return nil
	}
	nft.DelTable(table)
	return nft.Flush()
}

func installRule(rule Rule) error {
	if useIptables() {
		return installIptables(rule)
	}
	err := installNftables(rule)
	if err != nil {
		return err
	}
	return nil
}

func ruleInstalled(rule Rule) (bool, error) {
	if useIptables() {
		for _, binary := range iptablesBinaries {
			if !iptablesExists(binary, rule) {
				return false, nil
			}
		}
		return true, nil
	}
	return nftablesExists(rule), nil
}

func removeRule(rule Rule) error {
	if useIptables() {
		return removeIptables(rule)
	}
	return removeNftables(rule)
}

func describeRule(rule Rule) string {
	spec := portSpec(rule)
	if useIptables() {
		return "iptables/ip6tables -t raw -I OUTPUT -p tcp --sport " + spec + " --tcp-flags RST RST -m comment --comment " + iptablesComment(rule.Tag) + " -j DROP"
	}
	return "nftables inet " + nftTableName(rule.Tag) + " output raw: ip/ip6 tcp sport " + spec + " rst drop"
}
