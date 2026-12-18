#!/usr/bin/env bash
set -euo pipefail

cd "$(dirname "$0")"
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
export RUNNER_TEMP="$tmp" GITHUB_STEP_SUMMARY="$tmp/summary"
export GITHUB_RUN_ID=123 GITHUB_REPOSITORY=example/app GITHUB_SERVER_URL=https://github.com
export GITHUB_SHA=abcdef000000 HEAD_SHA=123456789abc

check_summary() {
    local target=$1 status=$2 expected=$3 result=0
    shift 3
    env "$@" bash summarize.sh "$target" 2>"$tmp/errors" || result=$?
    if [[ "$result" != "$status" ]] || ! grep -Fq "$expected" "$tmp/report.md"; then
        cat "$tmp/errors" "$tmp/report.md" >&2
        exit 1
    fi
    grep -Fq "/commit/$HEAD_SHA)" "$tmp/report.md"
    if [[ "$expected" != Все* ]] && grep -Eq 'всё прошло|Все [0-9]+ провер' "$tmp/report.md"; then
        echo 'Incomplete or failed report announced success' >&2
        exit 1
    fi
}

check_summary backend 1 'Успешно 0 из 10. Ошибок 0, пропущено 10, отменено 0.'
export R_OXLINT=success R_ESLINT=success R_BUN_TEST=success R_TYPECHECK=success R_BUILD=success R_DOCKER=success
check_summary frontend 0 'Все 6 проверок прошли'
check_summary frontend 1 'пропущено 0, отменено 1' R_TYPECHECK=cancelled
check_summary frontend 1 'Успешно 5 из 6' R_DOCKER=skipped
check_summary frontend 0 'Успешно 5 из 6' R_DOCKER=skipped SKIP_DOCKER=true
check_summary frontend 1 'Успешно 4 из 6' R_TYPECHECK=skipped R_DOCKER=skipped SKIP_DOCKER=true
# The workflow's Conclude step propagates explicit failures after upload.
check_summary frontend 0 'Упала 1 проверка из 6' R_ESLINT=failure
check_summary frontend 1 'Ошибок 1, пропущено 1' R_ESLINT=failure R_BUILD=skipped
export R_GOFMT=success R_VET=success R_TEST=success R_LINT=success R_SMOKE=success R_SQLC=success R_OAPI_V1=success R_OAPI_V2=success
check_summary backend 0 'Все 10 проверок прошли'
echo 'CI summary tests passed'
