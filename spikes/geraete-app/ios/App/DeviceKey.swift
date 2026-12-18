// The two keys of the device.
//
// approval: signs approvals. On a device it is in the Secure Enclave and
//           opens only with the current biometry, never with the passcode.
// plain:    signs rejections and fetches. It needs no biometry, so a
//           rejection is as fast as on the Mac and reading needs no Face ID.
//
// In the simulator both are software keys in a file of the app container.
// The simulator build has no call of LocalAuthentication and no call of the
// keychain, so no dialog can appear on the Mac.
import CryptoKit
import Foundation
#if !targetEnvironment(simulator)
import LocalAuthentication
import Security
#endif

enum KeyError: LocalizedError {
    case noEnclave
    case cancelled
    case refused(String)

    var errorDescription: String? {
        switch self {
        case .noEnclave: return "This device has no Secure Enclave."
        case .cancelled: return "\(DeviceKeys.biometry.name) was stopped. Try again or reject the request."
        case .refused(let code): return "The key did not open (\(code))."
        }
    }
}

struct DeviceKeys: Codable, Sendable {
    /// A software key (simulator) or the encrypted form that only this
    /// Secure Enclave can open (device).
    let approval, plain: Data
    let approvalPublic, plainPublic: Data

    var fingerprint: String { Wire.fingerprint(approvalPublic) }

    #if targetEnvironment(simulator)
    static let kind = "SIMULATOR: software key, no biometry"
    static let biometry = (name: "Face ID", icon: "faceid")

    static func create() throws -> DeviceKeys {
        let a = P256.Signing.PrivateKey(), r = P256.Signing.PrivateKey()
        return DeviceKeys(approval: a.rawRepresentation, plain: r.rawRepresentation,
                          approvalPublic: a.publicKey.x963Representation, plainPublic: r.publicKey.x963Representation)
    }

    func signApproval(_ payload: Data, reason: String) async throws -> Data {
        try Self.sign(approval, Domain.decision, payload)
    }

    func signPlain(_ domain: String, _ payload: Data) async throws -> Data {
        try Self.sign(plain, domain, payload)
    }

    private static func sign(_ raw: Data, _ domain: String, _ payload: Data) throws -> Data {
        try P256.Signing.PrivateKey(rawRepresentation: raw)
            .signature(for: Data(domain.utf8) + payload).derRepresentation
    }
    #else
    static let kind = "Secure Enclave, current biometry only"

    /// Touch ID (for example iPad Air 4, in the top button) or Face ID. The
    /// question opens no dialog.
    static let biometry: (name: String, icon: String) = {
        let context = LAContext()
        _ = context.canEvaluatePolicy(.deviceOwnerAuthenticationWithBiometrics, error: nil)
        return context.biometryType == .touchID ? ("Touch ID", "touchid") : ("Face ID", "faceid")
    }()

    static func create() throws -> DeviceKeys {
        guard SecureEnclave.isAvailable else { throw KeyError.noEnclave }
        let a = try SecureEnclave.P256.Signing.PrivateKey(accessControl: access([.privateKeyUsage, .biometryCurrentSet]))
        let r = try SecureEnclave.P256.Signing.PrivateKey(accessControl: access([.privateKeyUsage]))
        return DeviceKeys(approval: a.dataRepresentation, plain: r.dataRepresentation,
                          approvalPublic: a.publicKey.x963Representation, plainPublic: r.publicKey.x963Representation)
    }

    private static func access(_ flags: SecAccessControlCreateFlags) throws -> SecAccessControl {
        var error: Unmanaged<CFError>?
        guard let acl = SecAccessControlCreateWithFlags(
            nil, kSecAttrAccessibleWhenUnlockedThisDeviceOnly, flags, &error)
        else { throw error!.takeRetainedValue() as Error }
        return acl
    }

    func signApproval(_ payload: Data, reason: String) async throws -> Data {
        let blob = approval
        return try await Task.detached {
            let context = LAContext()
            context.localizedReason = reason
            context.localizedFallbackTitle = ""  // no button for the passcode
            context.localizedCancelTitle = "Back"
            context.touchIDAuthenticationAllowableReuseDuration = 0
            do {
                let key = try SecureEnclave.P256.Signing.PrivateKey(dataRepresentation: blob, authenticationContext: context)
                return try key.signature(for: Data(Domain.decision.utf8) + payload).derRepresentation
            } catch let error as LAError where error.code == .userCancel || error.code == .systemCancel {
                throw KeyError.cancelled
            } catch {
                let e = error as NSError
                throw KeyError.refused("\(e.domain) \(e.code)")
            }
        }.value
    }

    func signPlain(_ domain: String, _ payload: Data) async throws -> Data {
        let blob = plain
        return try await Task.detached {
            try SecureEnclave.P256.Signing.PrivateKey(dataRepresentation: blob)
                .signature(for: Data(domain.utf8) + payload).derRepresentation
        }.value
    }
    #endif
}
