#!/usr/bin/env bash
set -euo pipefail

WORKSPACE="${GITHUB_WORKSPACE:-$(pwd)}"
PARENT="$(dirname "${WORKSPACE}")"
SING_QUIC_DIR="${PARENT}/sing-quic"

SING_QUIC_REPO="${FORK_SING_QUIC_REPO:-https://github.com/BanYeHanFeng/sing-quic.git}"
SING_QUIC_REF="${1:-${FORK_SING_QUIC_REF:-udpx-dev}}"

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
