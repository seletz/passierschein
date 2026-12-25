#if !targetEnvironment(simulator) || A38_COMPILE_ENCLAVE
// The keys of a device build. Both are in the Secure Enclave. Without a
// Secure Enclave or without biometry there is no key and no enrolment; there
// is no second way.
//
// A38_COMPILE_ENCLAVE compiles this file in the simulator too, only to find
// errors (mise run device-app:check). The app never uses it there.
import CryptoKit
import Foundation
import LocalAuthentication
import Security

#if !targetEnvironment(simulator)
typealias PlatformKeys = EnclaveKeys

/// Touch ID or Face ID. The question opens no dialog.
enum Biometry {
    private static let touch: Bool = {
        let context = LAContext()
        _ = context.canEvaluatePolicy(.deviceOwnerAuthenticationWithBiometrics, error: nil)
        return context.biometryType == .touchID
    }()
    static var name: String { touch ? "Touch ID" : "Face ID" }
    static var icon: String { touch ? "touchid" : "faceid" }
}
#endif

enum KeyError: LocalizedError {
    case noEnclave, cancelled
    case refused(String)

    var errorDescription: String? {
        switch self {
        case .noEnclave: return UIText.keyNoEnclave
        case .cancelled: return UIText.keyCancelled(Biometry.name)
        case .refused(let code): return UIText.keyRefused(Biometry.name, code)
        }
    }
}

struct EnclaveKeys: DeviceKeys, Codable {
    /// The encrypted form. Only this Secure Enclave can open it.
    private let approval, plain: Data
    let approvalPublic, plainPublic: Data

    static func create() throws -> EnclaveKeys {
        guard SecureEnclave.isAvailable else { throw KeyError.noEnclave }
        // biometryCurrentSet: no passcode, and a change of the biometry makes
        // the key invalid.
        let approval = try SecureEnclave.P256.Signing.PrivateKey(
            accessControl: access([.privateKeyUsage, .biometryCurrentSet]))
        let plain = try SecureEnclave.P256.Signing.PrivateKey(accessControl: access([.privateKeyUsage]))
        return EnclaveKeys(approval: approval.dataRepresentation, plain: plain.dataRepresentation,
                           approvalPublic: approval.publicKey.x963Representation,
                           plainPublic: plain.publicKey.x963Representation)
    }

    private static func access(_ flags: SecAccessControlCreateFlags) throws -> SecAccessControl {
        guard let control = SecAccessControlCreateWithFlags(
            nil, kSecAttrAccessibleWhenUnlockedThisDeviceOnly, flags, nil)
        else { throw KeyError.noEnclave }
        return control
    }

    func signApproval(_ payload: Data, reason: String) async throws -> Data {
        let blob = approval
        // The signature waits for the human, so it runs off the main actor.
        return try await Task.detached {
            let context = LAContext()
            context.localizedReason = reason
            context.localizedFallbackTitle = ""  // no button for the passcode
            context.localizedCancelTitle = UIText.back
            context.touchIDAuthenticationAllowableReuseDuration = 0
            do {
                return try SecureEnclave.P256.Signing.PrivateKey(dataRepresentation: blob, authenticationContext: context)
                    .signature(for: Data(Domain.approval.utf8) + payload).derRepresentation
            } catch let error as LAError where [.userCancel, .systemCancel, .appCancel].contains(error.code) {
                throw KeyError.cancelled
            } catch {
                let error = error as NSError
                throw KeyError.refused("\(error.domain) \(error.code)")
            }
        }.value
    }

    func signPlain(_ use: PlainUse, _ payload: Data) async throws -> Data {
        let blob = plain
        return try await Task.detached {
            try SecureEnclave.P256.Signing.PrivateKey(dataRepresentation: blob)
                .signature(for: Data(use.domain.utf8) + payload).derRepresentation
        }.value
    }
}
#endif
