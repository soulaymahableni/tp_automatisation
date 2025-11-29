#!/usr/bin/env python3
import requests
url = "https://example.com"
try:
    r = requests.get(url, timeout=10)
    if r.status_code == 200:
        print(url, "accessible (200)")
    else:
        print(url, "retourne", r.status_code)
except Exception as e:
    print("Erreur:", e)
