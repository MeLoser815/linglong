#!/usr/bin/env python3
import json, urllib.request

def req(method, url, data=None, token=None):
    headers = {"Content-Type": "application/json"}
    if token:
        headers["Authorization"] = f"Bearer {token}"
    body = None if data is None else json.dumps(data).encode()
    r = urllib.request.Request(url, data=body, headers=headers, method=method)
    with urllib.request.urlopen(r) as resp:
        return resp.status, json.load(resp)

st, health = req("GET", "http://127.0.0.1:8080/api/health")
print("health", st, health)
st, login = req("POST", "http://127.0.0.1:8080/api/auth/login", {"username": "admin", "password": "admin123"})
print("login", st, login["data"]["user"])
token = login["data"]["token"]
st, stats = req("GET", "http://127.0.0.1:8080/api/dashboard/stats", token=token)
d = stats["data"]
print("stats", st, "orders", d["order_count"], "comm", d["commission_amount"], "merchants", d["merchant_count"], "agents", d["agent_count"])
st, comm = req("GET", "http://127.0.0.1:8080/api/commissions?page=1&page_size=5", token=token)
print("commissions", st, "total", comm["data"]["total"])
st, orders = req("GET", "http://127.0.0.1:8080/api/orders?page=1&page_size=5", token=token)
print("orders", st, "total", orders["data"]["total"])
