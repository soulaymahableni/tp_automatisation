#!/usr/bin/env python3
import os
import time
from pathlib import Path

TARGET = Path("/var/log/myapp")
DAYS = 7
now = time.time()
if TARGET.is_dir():
    for f in TARGET.rglob("*.log"):
        if f.is_file() and (now - f.stat().st_mtime) > DAYS * 86400:
            print("Supprime:", f)
            f.unlink()
else:
    print("Dossier", TARGET, "introuvable")
