import unittest
from scripts.release_gate import blockers

class ReleaseGateTest(unittest.TestCase):
    def test_bootstrap_cannot_be_released(self):
        self.assertIn("released_core_qualified", blockers({"qualification": {"released_core_qualified": False}}))
    def test_missing_security_flags_fail_closed(self):
        self.assertIn("dynamic_http_qualified", blockers({"qualification": {}}))
    def test_strings_and_numbers_are_not_approval(self):
        q = {"released_core_qualified": "true", "registry_installation_qualified": 1}
        self.assertIn("released_core_qualified", blockers({"qualification": q}))
        self.assertIn("registry_installation_qualified", blockers({"qualification": q}))
    def test_all_prerequisites_are_required(self):
        from scripts.release_gate import REQUIRED
        q = dict.fromkeys(REQUIRED, True)
        self.assertEqual(blockers({"qualification": q}), [])
        for key in REQUIRED:
            self.assertEqual(blockers({"qualification": {**q, key: False}}), [key])
    def test_non_table_is_rejected(self):
        self.assertIn("released_core_qualified", blockers({"qualification": []}))
