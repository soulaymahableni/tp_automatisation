#!/usr/bin/env bash
SERVICE="nginx"
sudo systemctl restart "$SERVICE"
if systemctl is-active --quiet "$SERVICE"; then
  echo "$SERVICE redémarré avec succès"
else
  echo "Échec du redémarrage de $SERVICE"
fi
