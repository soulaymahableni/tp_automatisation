#!/usr/bin/env bash
THRESHOLD=10
USAGE=$(df --output=pcent / | tail -1 | tr -dc '0-9')
if [ "$USAGE" -ge $((100-THRESHOLD)) ]; then
  echo "ALERTE: Espace libre < ${THRESHOLD}% (utilisé ${USAGE}%)"
else
  echo "OK: utilisation ${USAGE}%"
fi
