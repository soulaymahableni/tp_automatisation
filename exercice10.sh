#!/usr/bin/env bash

SRC="/etc"
DEST="/tmp/backup.zip"

if [ -d "$SRC" ]; then
  zip -r "$DEST" "$SRC"
  echo "Archive créée: $DEST"
else
  echo "Source introuvable: $SRC"
fi

