#!/usr/bin/env bash
# 릴리스 버전 6.4.N을 출력한다. N은 그 커밋까지 desktop/를 바꾼 커밋 수라 main에 쌓일수록 커진다.
# --full-history: 기본 단순화는 머지 때 한쪽 부모만 따라가 N이 줄 수 있다(revert 뒤 브랜치 머지 등)
# 윈도우 파일 버전의 각 자리는 65535까지라 넘으면 실패한다.
set -euo pipefail
n=$(git -C "$(dirname "$0")/../../.." rev-list --count --full-history "${1:-HEAD}" -- desktop)
if [ "$n" -gt 65535 ]; then
    echo "desktop 커밋 수 $n 이 65535를 넘었습니다. 버전 앞자리를 올리세요." >&2
    exit 1
fi
echo "6.4.$n"
