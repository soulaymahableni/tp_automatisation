#!/usr/bin/env bash
URL="https://example.com"
if curl -s -o /dev/null -w "%{http_code}" "$URL" | grep -q "^200$"; then
  echo "$URL accessible (200)"
else
  echo "Problème d'accès à $URL"
fi
