#!/usr/bin/env python3
from datetime import datetime

with open("/var/log/mon_script_python.log", "a") as f:
    f.write(f"Script Python exécuté le {datetime.now()}\n")
