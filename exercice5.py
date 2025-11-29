#!/usr/bin/env python3
import shutil
threshold = 10  # %
total, used, free = shutil.disk_usage("/")
free_percent = free / total * 100
if free_percent < threshold:
    print(f"ALERTE: Espace libre {free_percent:.1f}% < {threshold}%")
else:
    print(f"OK: espace libre {free_percent:.1f}%")
