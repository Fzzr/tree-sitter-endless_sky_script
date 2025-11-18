from unittest import TestCase

from tree_sitter import Language, Parser
import tree_sitter_endless_sky_script


class TestLanguage(TestCase):
    def test_can_load_grammar(self):
        try:
            Parser(Language(tree_sitter_endless_sky_script.language()))
        except Exception:
            self.fail("Error loading Endless Sky Script grammar")
