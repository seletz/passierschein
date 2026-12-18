// The QR code of the enrolment (UC21, D108).
import AppKit
import CoreImage
import Testing
@testable import A38ApprovalUI

@MainActor
@Suite("QR code of the enrolment")
struct QRCodeTests {
    @Test("A reader gets the exact text", arguments: [80, 400, 900])
    func roundTrip(length: Int) throws {
        let text = String((#"{"v":1,"auth_key":"beispiel-auth-key-"# + String(repeating: "aB3-", count: 250)).prefix(length))
        let small = try #require(EnrolmentView.qrImage(text))
        let large = CIImage(cgImage: small).transformed(by: CGAffineTransform(scaleX: 8, y: 8))
        let reader = try #require(CIDetector(ofType: CIDetectorTypeQRCode, context: nil, options: nil))
        #expect(reader.features(in: large).compactMap { ($0 as? CIQRCodeFeature)?.messageString } == [text])
    }

    @Test("A text that is too long gives no picture")
    func tooLong() {
        #expect(EnrolmentView.qrImage(String(repeating: "a", count: 3000)) == nil)
    }
}
