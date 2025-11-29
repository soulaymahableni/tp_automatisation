#!/usr/bin/env python3
import subprocess
service = "nginx"
subprocess.run(["sudo","systemctl","restart",service])
res = subprocess.run(["systemctl","is-active",service], capture_output=True, text=True)
print(service, res.stdout.strip())
