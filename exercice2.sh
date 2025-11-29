#!/usr/bin/env bash
TARGET="/var/log/myapp"
if [ -d "$TARGET" ]; then
  find "$TARGET" -type f -name "*.log" -mtime +7 -print -delete
else
  echo "Dossier $TARGET introuvable"
fi
