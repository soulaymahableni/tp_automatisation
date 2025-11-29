#!/usr/bin/env python3
import subprocess, sys
user = sys.argv[1] if len(sys.argv)>1 else "omelkir"
out = subprocess.check_output(["pgrep","-u",user]).decode().strip().splitlines()
print(len([l for l in out if l.strip()]))
