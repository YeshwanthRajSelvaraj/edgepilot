import json
from pathlib import Path
import unittest
from snapshot import build, units


class SnapshotTest(unittest.TestCase):
    def setUp(self):
        self.nodes = json.loads(Path("examples/nodes.json").read_text())
        self.pods = json.loads(Path("examples/pods.json").read_text())

    def test_quantities(self):
        self.assertEqual(units("2Gi", False), 2048)
        self.assertEqual(units("2", True), 2000)
        with self.assertRaises(ValueError):
            units("200Ki", False)

    def test_existing_load(self):
        self.pods["items"][0]["spec"]["nodeName"] = "edge"
        self.nodes["items"][1]["spec"] = {"unschedulable": True}
        plan = build(self.nodes, self.pods)
        self.assertEqual(len(plan["Jobs"]), 7)
        self.assertEqual(len(plan["Nodes"]), 2)
        self.assertEqual(plan["Nodes"][0]["CPU"], 2250)

    def test_affinity_rejected(self):
        self.pods["items"][0]["spec"]["affinity"] = {"nodeAffinity": True}
        with self.assertRaises(ValueError):
            build(self.nodes, self.pods)
