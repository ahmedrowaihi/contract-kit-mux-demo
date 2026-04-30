import Foundation

public extension SigningKeysAPI {
    /// GET /system/v1/signing-keys
    func listSigningKeys(
        limit: Int32? = nil,
        page: Int32? = nil
    ) async throws -> ListSigningKeysResponse {
        return try await self.listSigningKeys(limit: limit, page: page, options: RequestOptions())
    }

    /// GET /system/v1/signing-keys
    func listSigningKeysWithResponse(
        limit: Int32? = nil,
        page: Int32? = nil
    ) async throws -> (ListSigningKeysResponse, HTTPURLResponse) {
        return try await self.listSigningKeysWithResponse(limit: limit, page: page, options: RequestOptions())
    }

    /// POST /system/v1/signing-keys
    func createSigningKey() async throws -> SigningKeyResponse {
        return try await self.createSigningKey(options: RequestOptions())
    }

    /// POST /system/v1/signing-keys
    func createSigningKeyWithResponse() async throws -> (SigningKeyResponse, HTTPURLResponse) {
        return try await self.createSigningKeyWithResponse(options: RequestOptions())
    }

    /// GET /system/v1/signing-keys/{SIGNING_KEY_ID}
    func getSigningKey(
        SIGNINGKEYID: String
    ) async throws -> SigningKeyResponse {
        return try await self.getSigningKey(SIGNINGKEYID: SIGNINGKEYID, options: RequestOptions())
    }

    /// GET /system/v1/signing-keys/{SIGNING_KEY_ID}
    func getSigningKeyWithResponse(
        SIGNINGKEYID: String
    ) async throws -> (SigningKeyResponse, HTTPURLResponse) {
        return try await self.getSigningKeyWithResponse(SIGNINGKEYID: SIGNINGKEYID, options: RequestOptions())
    }

    /// DELETE /system/v1/signing-keys/{SIGNING_KEY_ID}
    func deleteSigningKey(
        SIGNINGKEYID: String
    ) async throws {
        try await self.deleteSigningKey(SIGNINGKEYID: SIGNINGKEYID, options: RequestOptions())
    }

    /// DELETE /system/v1/signing-keys/{SIGNING_KEY_ID}
    func deleteSigningKeyWithResponse(
        SIGNINGKEYID: String
    ) async throws -> HTTPURLResponse {
        return try await self.deleteSigningKeyWithResponse(SIGNINGKEYID: SIGNINGKEYID, options: RequestOptions())
    }
}
