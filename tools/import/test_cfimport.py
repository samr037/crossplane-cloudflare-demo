"""Offline tests of cfimport.py (no cluster, no Cloudflare): python3 -m unittest tools/import/test_cfimport.py"""
import os
import sys
import tempfile
import unittest

import yaml

sys.path.insert(0, os.path.dirname(__file__))
import cfimport  # noqa: E402

CAT = cfimport.Catalog()
ZONE = "0123456789abcdef0123456789abcdef"
ACC = "fedcba9876543210fedcba9876543210"


def secret_kind():
    for t, e in CAT.by_tf.items():
        for k in e["forProvider"].get("properties", {}):
            if k.endswith("SecretRef"):
                return t, k[: -len("SecretRef")]
    raise AssertionError("no kind with a secret field")


def tf_resource(rtype, name, values, index=None):
    r = {"address": f"{rtype}.{name}", "mode": "managed", "type": rtype, "name": name, "values": values}
    if index is not None:
        r["index"] = index
    return r


class CatalogTest(unittest.TestCase):
    def test_kinds_and_terraform_types(self):
        self.assertGreater(len(CAT.by_tf), 250)
        e = CAT.by_tf["cloudflare_dns_record"]
        self.assertEqual((e["group"], e["kind"], e["plural"]), ("dns.cloudflare.m.crossplane.io", "DnsRecord", "dnsrecords"))

    def test_camel(self):
        self.assertEqual(cfimport.camel("zone_id"), "zoneId")
        self.assertEqual(cfimport.camel("url_hostname"), "urlHostname")
        self.assertEqual(cfimport.camel("ttl"), "ttl")


class TfstateTest(unittest.TestCase):
    def setUp(self):
        stype, sfield = secret_kind()
        self.secret_field = sfield
        state = {"values": {"root_module": {
            "resources": [
                tf_resource("cloudflare_dns_record", "www", {
                    "id": "rec1", "zone_id": ZONE, "name": "www.example.com", "type": "A", "content": "192.0.2.1",
                    "ttl": 300, "proxied": False, "comment": None, "tags": [], "priority": None,
                    "settings": {"ipv4_only": None, "ipv6_only": None},
                    "created_on": "2026-01-01T00:00:00Z", "modified_on": "2026-01-02T00:00:00Z", "proxiable": True}),
                tf_resource("cloudflare_dns_record", "mx", {
                    "id": "rec2", "zone_id": ZONE, "name": "example.com", "type": "MX", "content": "mx.example.com",
                    "ttl": 1, "priority": 10}, index="a"),
                tf_resource("cloudflare_dns_record", "mx", {
                    "id": "rec3", "zone_id": ZONE, "name": "example.com", "type": "MX", "content": "mx2.example.com",
                    "ttl": 1, "priority": 20}, index="b"),
                tf_resource("cloudflare_not_a_real_type", "x", {"id": "zzz"}),
                tf_resource(stype, "basic", {"id": "s1", "account_id": ACC, sfield: "hunter2"}),
                {"address": "data.cloudflare_zone.z", "mode": "data", "type": "cloudflare_zone", "name": "z", "values": {}},
            ],
            "child_modules": [{"resources": [
                tf_resource("cloudflare_zero_trust_access_application", "app", {
                    "id": "app1", "account_id": ACC, "name": "Wiki", "type": "self_hosted",
                    "domain": "wiki.example.com", "session_duration": "24h",
                    "cors_headers": {"allowed_methods": ["GET"], "max_age": 600}}),
            ]}],
        }}}
        self.ms, self.report = cfimport.from_tfstate(state, CAT, "team-web", "default")
        self.by = {(m["kind"], m["metadata"]["name"]): m for m in self.ms}

    def test_dns_record(self):
        m = self.by[("DnsRecord", "www")]
        self.assertEqual(m["metadata"]["annotations"][cfimport.EXT], "rec1")
        self.assertEqual(m["spec"]["managementPolicies"], ["Observe"])
        fp = m["spec"]["forProvider"]
        self.assertEqual(fp, {"zoneId": ZONE, "name": "www.example.com", "type": "A", "content": "192.0.2.1",
                              "ttl": 300, "proxied": False})

    def test_computed_and_empty_fields_dropped(self):
        fp = self.by[("DnsRecord", "www")]["spec"]["forProvider"]
        for k in ("createdOn", "modifiedOn", "proxiable", "id", "comment", "tags", "settings", "priority"):
            self.assertNotIn(k, fp)

    def test_for_each_index_gives_distinct_names(self):
        self.assertIn(("DnsRecord", "mx-a"), self.by)
        self.assertIn(("DnsRecord", "mx-b"), self.by)
        self.assertEqual(self.by[("DnsRecord", "mx-a")]["spec"]["forProvider"]["priority"], 10)

    def test_nested_module_and_objects(self):
        fp = self.by[("ZeroTrustAccessApplication", "app")]["spec"]["forProvider"]
        self.assertEqual(fp["sessionDuration"], "24h")
        self.assertEqual(fp["corsHeaders"]["allowedMethods"], ["GET"])

    def test_unknown_types_and_data_sources_skipped(self):
        self.assertTrue(any("cloudflare_not_a_real_type" in r and r.startswith("SKIP") for r in self.report))
        self.assertFalse(any("data.cloudflare_zone" in r for r in self.report))

    def test_secret_never_copied(self):
        m = next(m for m in self.ms if m["metadata"]["name"] == "basic")
        self.assertNotIn("hunter2", yaml.safe_dump(m))
        self.assertTrue(any("sensitive" in r for r in self.report))

    def test_output_files(self):
        with tempfile.TemporaryDirectory() as d:
            cfimport.write(self.ms, self.report, d)
            with open(os.path.join(d, "dnsrecord.yaml")) as f:
                docs = list(yaml.safe_load_all(f))
            self.assertEqual(len(docs), 3)
            self.assertTrue(os.path.exists(os.path.join(d, "REPORT.txt")))


class DnsTest(unittest.TestCase):
    def test_records(self):
        recs = [{"id": "r1", "type": "A", "name": "www.example.com"},
                {"id": "r2", "type": "A", "name": "www.example.com"},
                {"id": "r3", "type": "TXT", "name": "example.com"}]
        ms, _ = cfimport.from_dns(recs, CAT, ZONE, "team-web", "default")
        names = [m["metadata"]["name"] for m in ms]
        self.assertEqual(names, ["a-www-example-com", "a-www-example-com-2", "txt-example-com"])
        self.assertTrue(all(m["spec"]["managementPolicies"] == ["Observe"] for m in ms))
        self.assertEqual(ms[1]["metadata"]["annotations"][cfimport.EXT], "r2")


class AdoptTest(unittest.TestCase):
    def obj(self, ready=True, policies=("Observe",)):
        return {"apiVersion": "dns.cloudflare.m.crossplane.io/v1alpha1", "kind": "DnsRecord",
                "metadata": {"name": "www", "namespace": "team-web", "uid": "u", "resourceVersion": "9",
                             "annotations": {cfimport.EXT: "rec1", "kubectl.kubernetes.io/last-applied-configuration": "{}"},
                             "labels": {"team": "web"}},
                "spec": {"managementPolicies": list(policies), "forProvider": {"zoneId": ZONE, "ttl": 60},
                         "providerConfigRef": {"kind": "ProviderConfig", "name": "default"}},
                "status": {"conditions": [{"type": "Ready", "status": "True" if ready else "False"}],
                           "atProvider": {"id": "rec1", "zoneId": ZONE, "name": "www.example.com", "type": "A",
                                          "content": "192.0.2.1", "ttl": 300, "proxied": False,
                                          "createdOn": "2026-01-01", "proxiable": True}}}

    def test_adopt(self):
        ms, _ = cfimport.adopt([self.obj()], CAT)
        m = ms[0]
        self.assertNotIn("managementPolicies", m["spec"])
        self.assertEqual(m["spec"]["forProvider"]["ttl"], 300)  # what Cloudflare has, not the stale spec
        self.assertEqual(m["spec"]["forProvider"]["content"], "192.0.2.1")
        self.assertNotIn("createdOn", m["spec"]["forProvider"])
        self.assertEqual(m["metadata"]["annotations"], {cfimport.EXT: "rec1"})
        self.assertEqual(m["metadata"]["labels"], {"team": "web"})
        self.assertNotIn("uid", m["metadata"])

    def test_not_ready_or_already_managed_skipped(self):
        ms, rep = cfimport.adopt([self.obj(ready=False), self.obj(policies=("*",))], CAT)
        self.assertEqual(ms, [])
        self.assertTrue(rep[0].startswith("WAIT"))


if __name__ == "__main__":
    unittest.main()
