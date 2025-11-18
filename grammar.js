/**
 * @file Endless Sky data file language
 * @author Benjamin Milman <bpmilman@gmail.com>
 * @license GPL3
 */

/// <reference types="tree-sitter-cli/dsl" />
// @ts-check

module.exports = grammar({
  name: "endless_sky_script",

  rules: {
    // TODO: add the actual grammar rules
    source_file: $ => "hello"
  }
});
