package tree_sitter_endless_sky_script_test

import (
	"testing"

	tree_sitter "github.com/tree-sitter/go-tree-sitter"
	tree_sitter_endless_sky_script "github.com/fzzr/tree-sitter-endless_sky_script/bindings/go"
)

func TestCanLoadGrammar(t *testing.T) {
	language := tree_sitter.NewLanguage(tree_sitter_endless_sky_script.Language())
	if language == nil {
		t.Errorf("Error loading Endless Sky Script grammar")
	}
}
