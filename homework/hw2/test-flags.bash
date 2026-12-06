#!/usr/bin/env bash

set -euo pipefail

PUBLIC_URL="${PUBLIC_URL:-http://localhost:8080}"
ADMIN_URL="${ADMIN_URL:-http://localhost:8081}"

fail() {
    echo "Ошибка: $*" >&2
    exit 1
}

check_eq() {
    local expected="$1"
    local actual="$2"
    local label="$3"
    if [[ "$actual" != "$expected" ]]; then
        fail "$label: ожидалось '$expected', получено '$actual'"
    fi
    echo "ОК: $label = '$actual'"
}

echo "== под =="
kubectl get pods -o name

echo
echo "== изначальное состояние, флаг должен быть выключен =="
state=$(curl -fsS "$ADMIN_URL/admin/feature")
check_eq '{"new-greeting":false}' "$state" "/admin/feature"

msg=$(curl -fsS "$PUBLIC_URL/message")
check_eq 'old-greeting' "$msg" "/message"

echo
echo "== включаем флаг =="
curl -fsS "$ADMIN_URL/admin/feature?enabled=true" >/dev/null
state=$(curl -fsS "$ADMIN_URL/admin/feature")
check_eq '{"new-greeting":true}' "$state" "/admin/feature"

msg=$(curl -fsS "$PUBLIC_URL/message")
check_eq 'new-greeting' "$msg" "/message"

echo
echo "== выключаем флаг =="
curl -fsS "$ADMIN_URL/admin/feature?enabled=false" >/dev/null
state=$(curl -fsS "$ADMIN_URL/admin/feature")
check_eq '{"new-greeting":false}' "$state" "/admin/feature"

msg=$(curl -fsS "$PUBLIC_URL/message")
check_eq 'old-greeting' "$msg" "/message"

echo
echo "== под, должен совпдаать с исходным =="
kubectl get pods -o name

pod=$(kubectl get pods -o jsonpath='{.items[0].metadata.name}')
restarts=$(kubectl get pod "$pod" -o jsonpath='{.status.containerStatuses[0].restartCount}')
echo "рестартов: $restarts"

echo
echo "ОК"