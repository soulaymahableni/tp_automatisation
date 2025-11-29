#!/usr/bin/env python3
import zipfile
import os

# Dossier à sauvegarder
src = "/etc"

# Fichier ZIP de destination
dst = "/tmp/backup.zip"

# Ouvre un fichier ZIP en mode écriture ("w")
with zipfile.ZipFile(dst, "w", zipfile.ZIP_DEFLATED) as zf:
    # Parcours récursif du dossier src
    for root, dirs, files in os.walk(src):
        for f in files:
            full = os.path.join(root, f)          # chemin complet
            # arcname : nom à l'intérieur de l'archive (on enlève le / initial)
            arcname = os.path.relpath(full, "/")
            try:
                zf.write(full, arcname)
            except Exception as e:
                print("Skip:", full, e)

print("Archive créée:", dst)
