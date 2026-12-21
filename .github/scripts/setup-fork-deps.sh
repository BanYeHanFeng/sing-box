#!/usr/bin/env bash
set -euo pipefail

WORKSPACE="${GITHUB_WORKSPACE:-$(pwd)}"
PARENT="$(dirname "${WORKSPACE}")"
SING_QUIC_DIR="${PARENT}/sing-quic"

SING_QUIC_REPO="${FORK_SING_QUIC_REPO:-https://github.com/BanYeHanFeng/sing-quic.git}"

# 解析 fork 依赖 ref（分支、标签或提交哈希）对应的提交短哈希
resolve_fork_sha() {
	local repo="$1" ref="$2" sha
	sha="$(git ls-remote "${repo}" "refs/heads/${ref}" | awk 'NR==1{print $1}')"
	[[ -n "${sha}" ]] || sha="$(git ls-remote "${repo}" "refs/tags/${ref}^{}" | awk 'NR==1{print $1}')"
	[[ -n "${sha}" ]] || sha="$(git ls-remote "${repo}" "refs/tags/${ref}" | awk 'NR==1{print $1}')"
	[[ -n "${sha}" ]] || sha="${ref}"
	printf '%s\n' "${sha:0:7}"
}

MODE="setup"
if [[ "${1:-}" == "--print-sha" ]]; then
	MODE="print-sha"
	shift
fi
SING_QUIC_REF="${1:-${FORK_SING_QUIC_REF:-udpx-dev}}"

if [[ "${MODE}" == "print-sha" ]]; then
	resolve_fork_sha "${SING_QUIC_REPO}" "${SING_QUIC_REF}"
	exit 0
fi

echo "::group::检出 fork 依赖仓库"
echo "sing-quic -> ${SING_QUIC_REPO} @ ${SING_QUIC_REF}"
git clone --depth=1 -b "${SING_QUIC_REF}" "${SING_QUIC_REPO}" "${SING_QUIC_DIR}"
echo "::endgroup::"

echo "::group::清理 fork 依赖的 replace"
while IFS= read -r module; do
	[[ -n "${module}" ]] || continue
	go mod edit -dropreplace="${module}" "${SING_QUIC_DIR}/go.mod"
	echo "sing-quic: 移除 replace ${module}"
done < <(go mod edit -json "${SING_QUIC_DIR}/go.mod" | python3 -c 'import json,sys; [print(r["Old"]["Path"]) for r in (json.load(sys.stdin).get("Replace") or [])]')
echo "::endgroup::"

echo "::group::生成 go.work"
(
	cd "${WORKSPACE}"
	go work init .
	go work use ../sing-quic
)

echo "go.work 内容："
cat "${WORKSPACE}/go.work"
echo "::endgroup::"

echo "✅ fork 依赖已就绪"
