#if targetEnvironment(simulator)
// The keys of the simulator build: software keys in a file of the app. They
// protect nothing. This file is empty in a build for a device, so no code of
// such a build can make or use a software key
// (device-app/scripts/check-sources.sh checks that).
import CryptoKit
import Foundation

typealias PlatformKeys = SoftwareKeys

/// What the app calls the biometry of the device. The simulator never asks.
enum Biometry {
    static let name = "Face ID"
    static let icon = "faceid"
}

struct SoftwareKeys: DeviceKeys, Codable {
    private let approval, plain: Data
    let approvalPublic, plainPublic: Data

    static func create() throws -> SoftwareKeys {
        let approval = P256.Signing.PrivateKey()
        let plain = P256.Signing.PrivateKey()
        return SoftwareKeys(approval: approval.rawRepresentation, plain: plain.rawRepresentation,
                            approvalPublic: approval.publicKey.x963Representation,
                            plainPublic: plain.publicKey.x963Representation)
    }

    func signApproval(_ payload: Data, reason: String) async throws -> Data {
        try Self.sign(approval, Domain.approval, payload)
    }

    func signPlain(_ use: PlainUse, _ payload: Data) async throws -> Data {
        try Self.sign(plain, use.domain, payload)
    }

    private static func sign(_ key: Data, _ domain: String, _ payload: Data) throws -> Data {
        try P256.Signing.PrivateKey(rawRepresentation: key)
            .signature(for: Data(domain.utf8) + payload).derRepresentation
    }
}
#endif
