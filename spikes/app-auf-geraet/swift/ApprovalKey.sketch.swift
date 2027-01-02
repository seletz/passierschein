// SKETCH, NOT BUILT, NOT RUN. It shows the calls of the native app (N).
import CryptoKit
import LocalAuthentication
import Security

enum ApprovalKey {
    /// Creates the key at enrolment. Only biometry opens it, never the
    /// device passcode. A new face or finger makes it invalid.
    static func create() throws -> SecureEnclave.P256.Signing.PrivateKey {
        var error: Unmanaged<CFError>?
        guard let acl = SecAccessControlCreateWithFlags(
            nil, kSecAttrAccessibleWhenUnlockedThisDeviceOnly,
            [.privateKeyUsage, .biometryCurrentSet], &error)
        else { throw error!.takeRetainedValue() }
        // The app stores key.dataRepresentation; only this enclave can use it.
        return try SecureEnclave.P256.Signing.PrivateKey(accessControl: acl)
    }

    /// Signs the binding that the app built from the checked offer.
    static func sign(_ payload: Data, keyData: Data, reason: String) throws -> Data {
        let context = LAContext()
        context.localizedReason = reason  // for example "2 Zugangsdaten für welt-a freigeben"
        let key = try SecureEnclave.P256.Signing.PrivateKey(
            dataRepresentation: keyData, authenticationContext: context)
        return try key.signature(for: Data("a38-approval-v1\n".utf8) + payload).derRepresentation
    }
}
