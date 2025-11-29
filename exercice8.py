#!/usr/bin/env python3
import os, heapq

files = []
for root, _, names in os.walk("."):
    for n in names:
        p = os.path.join(root, n)
        try:
            s = os.path.getsize(p)
            files.append((s, p))
        except:
            pass

for s, p in heapq.nlargest(5, files):
    print(f"{s} bytes\t{p}")
