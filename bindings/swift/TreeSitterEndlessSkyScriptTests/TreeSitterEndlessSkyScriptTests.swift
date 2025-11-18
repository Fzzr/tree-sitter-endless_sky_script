import XCTest
import SwiftTreeSitter
import TreeSitterEndlessSkyScript

final class TreeSitterEndlessSkyScriptTests: XCTestCase {
    func testCanLoadGrammar() throws {
        let parser = Parser()
        let language = Language(language: tree_sitter_endless_sky_script())
        XCTAssertNoThrow(try parser.setLanguage(language),
                         "Error loading Endless Sky Script grammar")
    }
}
