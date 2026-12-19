import Foundation
import Testing
@testable import DeviceApp

/// The daemon sends a key and two arguments, the number and the name. iOS
/// puts them into the text of the app (docs/reference/87-protokoll-des-geraets.md).
struct NotificationTests {
    private static let page = URL(filePath: #filePath).deletingLastPathComponent()
        .appending(path: "../../docs/reference/87-protokoll-des-geraets.md").standardizedFileURL
    static var pageExists: Bool { FileManager.default.fileExists(atPath: page.path) }

    private func text(_ key: String, _ language: String) throws -> String {
        let path = try #require(Bundle.main.path(forResource: language, ofType: "lproj"), "no language \(language)")
        let text = try #require(Bundle(path: path)).localizedString(forKey: key, value: "(missing)", table: nil)
        try #require(text != "(missing)", "no text for \(key) in \(language)")
        return text
    }

    @Test(arguments: [
        ("REQUEST_WAITS", "en", "1", "A request waits.\nwelt-a"),
        ("REQUEST_WAITS", "de", "1", "Eine Anfrage wartet.\nwelt-a"),
        ("REQUESTS_WAIT", "en", "2", "2 requests wait.\nwelt-a"),
        ("REQUESTS_WAIT", "de", "2", "2 Anfragen warten.\nwelt-a"),
    ])
    func eachKeyHasItsText(key: String, language: String, number: String, shown: String) throws {
        #expect(String(format: try text(key, language), number, "welt-a") == shown)
    }

    /// A name is an argument. It is never a format.
    @Test func aNameWithAPercentSignStaysAsItIs() throws {
        #expect(String(format: try text("REQUESTS_WAIT", "en"), "2", "%1$@ %d") == "2 requests wait.\n%1$@ %d")
    }

    /// The page comes with issue 223. Without it, this test shows as skipped.
    @Test(.enabled(if: pageExists, "the page of the protocol is not on this branch"))
    func eachKeyOfTheReferencePageIsInTheApp() throws {
        let page = try String(contentsOf: Self.page, encoding: .utf8)
        let keys = page.matches(of: /(?m)^\| `([A-Z][A-Z_]+)` \|/).map { String($0.1) }
        #expect(keys.count >= 2, "the table of the keys has another form")
        for key in keys {
            for language in ["en", "de"] { _ = try text(key, language) }
        }
    }
}
