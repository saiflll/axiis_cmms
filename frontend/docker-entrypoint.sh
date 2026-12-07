#!/bin/sh
# ==============================================================================
# docker-entrypoint.sh — AXIIS Frontend
#
# Jalankan setiap kali container start (bukan hanya saat build).
# Inject nilai env ke runtime-env.js supaya frontend SPA bisa membaca
# konfigurasi tanpa rebuild image.
#
# Variabel yang bisa di-set via docker compose environment:
#   API_URL                (default: "/" — proxy via nginx ke backend:8080)
#   HOME_URL               (default: https://axiis.id)
#   INVITATION_VIA_EMAIL   (default: false)
#   ... (lihat daftar lengkap di bawah)
# ==============================================================================

set -e

API_URL="${API_URL:-/}"

# Pastikan trailing slash
case "$API_URL" in
  */) ;;
  *)  API_URL="${API_URL}/" ;;
esac

RUNTIME_ENV_FILE="/usr/share/nginx/html/runtime-env.js"

cat > "$RUNTIME_ENV_FILE" <<EOF
window.__RUNTIME_CONFIG__ = {
  "NODE_ENV": "production",
  "API_URL": "${API_URL}",
  "HOME_URL": "${HOME_URL:-https://axiis.id}",
  "INVITATION_VIA_EMAIL": "${INVITATION_VIA_EMAIL:-false}",
  "GOOGLE_TRACKING_ID": "${GOOGLE_TRACKING_ID:-}",
  "GOOGLE_KEY": "${GOOGLE_KEY:-}",
  "CLOUD_VERSION": "${CLOUD_VERSION:-false}",
  "ENABLE_SSO": "${ENABLE_SSO:-false}",
  "OAUTH2_PROVIDER": "${OAUTH2_PROVIDER:-}",
  "LOGO_PATHS": "${LOGO_PATHS:-}",
  "CUSTOM_COLORS": "${CUSTOM_COLORS:-}",
  "BRAND_CONFIG": "${BRAND_CONFIG:-}",
  "DEMO_LINK": "${DEMO_LINK:-}",
  "PADDLE_SECRET_TOKEN": "${PADDLE_SECRET_TOKEN:-}",
  "PADDLE_ENVIRONMENT": "${PADDLE_ENVIRONMENT:-production}",
  "RECAPTCHA_SITE_KEY": "${RECAPTCHA_SITE_KEY:-}",
  "LDAP_ENABLED": "${LDAP_ENABLED:-false}",
  "CLARITY_ID": "${CLARITY_ID:-}",
  "SENTRY_DSN": "${SENTRY_DSN:-}",
  "SENTRY_ENVIRONMENT": "${SENTRY_ENVIRONMENT:-production}",
  "SENTRY_RELEASE": "${SENTRY_RELEASE:-}"
};
EOF

echo "[axiis-fe] runtime-env.js ditulis — API_URL=${API_URL}"

# Jaring pengaman: bila image lama masih memuat placeholder hasil build
# (REACT_APP_API_URL=REPLACED_BY_ENTRYPOINT), ganti juga di bundle JS.
# Placeholder itu di-inline CRA dan menang atas runtime-env.js.
for f in /usr/share/nginx/html/static/js/*.js; do
  [ -f "$f" ] || continue
  if grep -q 'REPLACED_BY_ENTRYPOINT' "$f"; then
    sed -i "s|REPLACED_BY_ENTRYPOINT|${API_URL}|g" "$f"
    echo "[axiis-fe] placeholder API diganti di $(basename "$f")"
  fi
done

exec "$@"
