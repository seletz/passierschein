// Makes the texts of a request safe to show. The rules are those of
// DisplayText in app/Sources/A38ApprovalCore.
import Foundation

enum DisplayText {
    /// A line break or a tab becomes a space. A control character or an
    /// invisible format character becomes U+FFFD, so that a text cannot hide
    /// or turn around another text.
    static func clean(_ text: String) -> String {
        var out = String.UnicodeScalarView()
        for scalar in text.unicodeScalars {
            switch scalar.properties.generalCategory {
            case .control: out.append(scalar == "\n" || scalar == "\r" || scalar == "\t" ? " " : "\u{FFFD}")
            case .format, .lineSeparator, .paragraphSeparator: out.append("\u{FFFD}")
            default: out.append(scalar)
            }
        }
        return String(out)
    }

    static func vaultTitle(account: String?, vault: String) -> String {
        guard let account else { return clean(vault) }
        return clean(account) + " · " + clean(vault)
    }

    /// One text of a command as one word of a shell, without loss. A plain
    /// word stays as it is. Another word gets single quotes. A word with a
    /// character that the human cannot see gets the form $'...' with an
    /// escape for that character.
    static func shellWord(_ word: String) -> String {
        let scalars = word.unicodeScalars
        if !scalars.isEmpty, scalars.allSatisfy(isPlain) { return word }
        guard scalars.contains(where: isInvisible) else {
            return "'" + word.replacingOccurrences(of: "'", with: "'\\''") + "'"
        }
        return "$'" + scalars.map { scalar in
            switch scalar {
            case "\n": return "\\n"
            case "\t": return "\\t"
            case "\\": return "\\\\"
            case "'": return "\\'"
            case _ where isInvisible(scalar): return String(format: "\\U%08X", scalar.value)
            default: return String(scalar)
            }
        }.joined() + "'"
    }

    private static func isPlain(_ scalar: Unicode.Scalar) -> Bool {
        ("a"..."z").contains(scalar) || ("A"..."Z").contains(scalar) || ("0"..."9").contains(scalar)
            || "_@%+=:,./-".unicodeScalars.contains(scalar)
    }

    private static func isInvisible(_ scalar: Unicode.Scalar) -> Bool {
        switch scalar.properties.generalCategory {
        case .control, .format, .lineSeparator, .paragraphSeparator, .unassigned, .privateUse: return true
        case .spaceSeparator: return scalar != " "
        default: return scalar.properties.isDefaultIgnorableCodePoint
        }
    }

    /// "4 h", "1 h 30 min", "15 min", "45 s".
    static func duration(_ seconds: Int64) -> String {
        if seconds < 60 { return "\(seconds) s" }
        let parts = [(seconds / 3600, "h"), (seconds % 3600 / 60, "min"), (seconds % 60, "s")]
        return parts.filter { $0.0 > 0 }.map { "\($0.0) \($0.1)" }.joined(separator: " ")
    }

    /// A time of the daemon in the time zone of the device.
    static func time(_ unix: Int64) -> String {
        Date(timeIntervalSince1970: TimeInterval(unix)).formatted(.dateTime.day().month().hour().minute())
    }

    /// A fingerprint in groups of four characters.
    static func grouped(_ hex: String) -> String {
        stride(from: 0, to: hex.count, by: 4).map { String(hex.dropFirst($0).prefix(4)) }.joined(separator: " ")
    }
}
