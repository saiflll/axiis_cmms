#!/bin/bash
# docker/db-init/00_init.sh
# Dijalankan satu kali oleh postgres image saat data directory kosong.
# Urutan: schema → seed → migration 001..026
# Script ini sengaja dibuat sederhana (bash + psql) supaya tidak butuh
# tool eksternal (flyway, liquibase, golang-migrate).

set -e

PSQL="psql -v ON_ERROR_STOP=1 --username=$POSTGRES_USER --dbname=$POSTGRES_DB"

echo "==> Menjalankan schema.sql ..."
$PSQL -f /docker-entrypoint-initdb.d/schema.sql

echo "==> Menjalankan seed.sql ..."
$PSQL -f /docker-entrypoint-initdb.d/seed.sql

echo "==> Menjalankan migrations ..."
for f in $(ls /docker-entrypoint-initdb.d/migrations/*.sql | sort); do
  echo "    -> $f"
  $PSQL -f "$f"
done

echo "==> Database AXIIS siap."
