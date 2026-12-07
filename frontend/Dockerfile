# ==============================================================================
# AXIIS Frontend — Dockerfile
# Multi-stage: install deps → build React → nginx serve
#
# Build ulang:
#   docker compose up -d --build frontend
# ==============================================================================

# ── Stage 1: install dependensi npm ───────────────────────────────────────────
FROM node:20-alpine AS deps

WORKDIR /app

# Install bun untuk install yang lebih cepat
RUN npm install -g bun@1 --silent

# Copy manifest dulu (cache layer — hanya rebuild jika package berubah)
COPY package.json ./
COPY package-lock.json* bun.lock* bun.lockb* ./

# Gunakan bun bila ada lockfile-nya, fallback ke npm ci
RUN if [ -f bun.lock ] || [ -f bun.lockb ]; then \
      bun install --frozen-lockfile; \
    else \
      npm ci --prefer-offline; \
    fi

# ── Stage 2: build React ──────────────────────────────────────────────────────
FROM node:20-alpine AS builder

WORKDIR /app

COPY --from=deps /app/node_modules ./node_modules

# Salin semua source
COPY . .

# ESLint di repo ini memiliki beberapa pre-existing warning yang menyebabkan
# build gagal dengan exit code 1 di mode CI. Nonaktifkan plugin ESLint saat
# Docker build — tidak memengaruhi kode yang berjalan.
ENV DISABLE_ESLINT_PLUGIN=true

# JANGAN set REACT_APP_API_URL di sini. CRA meng-inline nilainya saat build dan
# getRuntimeValue() memprioritaskan process.env.REACT_APP_API_URL di atas
# window.__RUNTIME_CONFIG__, sehingga API_URL dari runtime-env.js (yang ditulis
# docker-entrypoint.sh saat container start) tidak akan pernah terpakai.
# Biarkan undefined agar nilai runtime dari runtime-env.js yang dipakai.

RUN npm run build

# ── Stage 3: nginx serve ──────────────────────────────────────────────────────
FROM nginx:1.27-alpine

# Salin hasil build React
COPY --from=builder /app/build /usr/share/nginx/html

# Konfigurasi nginx (proxy API ke backend:8080 + SPA fallback)
COPY nginx.conf /etc/nginx/conf.d/default.conf

# Header proxy bersama (dipakai oleh semua location di nginx.conf)
COPY proxy_params /etc/nginx/proxy_params

# Entrypoint: inject API_URL ke runtime-env.js lalu start nginx
COPY docker-entrypoint.sh /docker-entrypoint.sh
RUN chmod +x /docker-entrypoint.sh

EXPOSE 80

ENTRYPOINT ["/docker-entrypoint.sh"]
CMD ["nginx", "-g", "daemon off;"]
