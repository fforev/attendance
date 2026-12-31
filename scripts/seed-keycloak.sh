#!/usr/bin/env bash
set -euo pipefail

export KC_CLI_PASSWORD="$KC_BOOTSTRAP_ADMIN_PASSWORD"

kcadm() {
  /opt/keycloak/bin/kcadm.sh "$@" \
    --no-config \
    --server http://localhost:8080 \
    --realm master \
    --user "$KC_BOOTSTRAP_ADMIN_USERNAME"
}

user_id=$(kcadm get users -r attendance \
  -q username=staff \
  -q exact=true \
  --fields id --format csv --noquotes)

if [[ "${1:-}" == "--print-id" ]]; then
  if [[ -z "$user_id" ]]; then
    echo "Test user not found" >&2
    exit 1
  fi

  echo "$user_id"
  exit 0
fi

if [[ -n "$user_id" ]]; then
  echo "Test user already exists"
  exit 0
fi

kcadm create users -r attendance \
  -s username=staff \
  -s enabled=true \
  -s email=staff@example.com \
  -s emailVerified=true \
  -s firstName=Test \
  -s lastName=Staff \
  -s 'credentials=[{"type":"password","value":"staff","temporary":false}]'
