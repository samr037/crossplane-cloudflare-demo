#!/usr/bin/env python3
"""Print the Cloudflare dashboard link of every managed resource in a namespace.

Usage: ./dashboard-links.py [namespace]   (default: cloudflare)
Links checked against the dashboard on 2026-12-02.
Needs the Account and Zone imports from 00-account-and-zone.yaml.
"""
import json
import subprocess
import sys

ns = sys.argv[1] if len(sys.argv) > 1 else "cloudflare"
items = json.loads(subprocess.check_output(["kubectl", "get", "managed", "-n", ns, "-o", "json"]))["items"]
D = "https://dash.cloudflare.com"


def ext(i):
    return i["metadata"].get("annotations", {}).get("crossplane.io/external-name", "")


acc = next((ext(i) for i in items if i["kind"] == "Account"), "<ACCOUNT_ID>")
ONE = f"{D}/{acc}/one"   # Zero Trust (Cloudflare One) pages
zones = {ext(i): i.get("status", {}).get("atProvider", {}).get("name") for i in items if i["kind"] == "Zone"}
default_zone = next(iter(zones.values()), "<ZONE>")


def url(i):
    k, e = i["kind"], ext(i)
    fp = i["spec"].get("forProvider", {})
    at = i.get("status", {}).get("atProvider", {})
    z = zones.get(fp.get("zoneId") or at.get("zoneId"), default_zone)
    bucket = fp.get("bucketName") or e
    tunnel = fp.get("tunnelId") or at.get("tunnelId") or e
    return {
        "Account": f"{D}/{acc}/home",
        "Zone": f"{D}/{acc}/{z}",
        "DnsRecord": f"{D}/{acc}/{z}/dns/records",
        "Ruleset": f"{D}/{acc}/{z}/security/security-rules",
        "RuleList": f"{D}/{acc}/configurations/lists/{e}",
        "TurnstileWidget": f"{D}/{acc}/turnstile/widget/{e}",
        "WorkersScript": f"{D}/{acc}/workers/services/view/{e}/production",
        "WorkersKvNamespace": f"{D}/{acc}/workers/kv/namespaces/{e}",
        "D1Database": f"{D}/{acc}/workers/d1/databases/{e}",
        "Queue": f"{D}/{acc}/workers/queues/{e}",
        "R2Bucket": f"{D}/{acc}/r2/default/buckets/{bucket}",
        "R2BucketCors": f"{D}/{acc}/r2/default/buckets/{bucket}/settings",
        "R2BucketLifecycle": f"{D}/{acc}/r2/default/buckets/{bucket}/settings",
        "ZeroTrustTunnelCloudflared": f"{D}/{acc}/tunnels/{tunnel}",
        "ZeroTrustTunnelCloudflaredConfig": f"{D}/{acc}/tunnels/{tunnel}",
        "ZeroTrustTunnelCloudflaredVirtualNetwork": f"{D}/{acc}/magic-networks/routes/virtual-networks",
        "ZeroTrustAccessGroup": f"{ONE}/access-controls/policies/rule-groups",
        "ZeroTrustAccessPolicy": f"{ONE}/access-controls/policies/{e}",
        "ZeroTrustAccessApplication": f"{ONE}/access-controls/apps/{fp.get('type', 'self_hosted').replace('_', '-')}/{e}/edit",
        "ZeroTrustAccessServiceToken": f"{ONE}/access-controls/service-credentials",
        "ZeroTrustList": f"{ONE}/reusable-components/lists",
        "ZeroTrustGatewayPolicy": f"{ONE}/traffic-controls/policies/{e}/details",
        "ApiToken": f"{D}/profile/api-tokens",
        "AccountToken": f"{D}/{acc}/api-tokens",
    }.get(k, f"{D}/{acc}")


for i in sorted(items, key=lambda x: (x["kind"], x["metadata"]["name"])):
    print(f'{i["kind"]:42} {i["metadata"]["name"]:24} {url(i)}')
