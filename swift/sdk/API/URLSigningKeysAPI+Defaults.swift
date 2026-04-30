import Foundation

public extension URLSigningKeysAPI {
    /// GET /video/v1/signing-keys
    func listUrlSigningKeys(
        limit: Int32? = nil,
        page: Int32? = nil
    ) async throws -> ListSigningKeysResponse {
        return try await self.listUrlSigningKeys(limit: limit, page: page, options: RequestOptions())
    }

    /// GET /video/v1/signing-keys
    func listUrlSigningKeysWithResponse(
        limit: Int32? = nil,
        page: Int32? = nil
    ) async throws -> (ListSigningKeysResponse, HTTPURLResponse) {
        return try await self.listUrlSigningKeysWithResponse(limit: limit, page: page, options: RequestOptions())
    }

    /// POST /video/v1/signing-keys
    func createUrlSigningKey() async throws -> SigningKeyCreateResponse {
        return try await self.createUrlSigningKey(options: RequestOptions())
    }

    /// POST /video/v1/signing-keys
    func createUrlSigningKeyWithResponse() async throws -> (SigningKeyCreateResponse, HTTPURLResponse) {
        return try await self.createUrlSigningKeyWithResponse(options: RequestOptions())
    }

    /// GET /video/v1/signing-keys/{SIGNING_KEY_ID}
    func getUrlSigningKey(
        SIGNINGKEYID: String
    ) async throws -> SigningKeyResponse {
        return try await self.getUrlSigningKey(SIGNINGKEYID: SIGNINGKEYID, options: RequestOptions())
    }

    /// GET /video/v1/signing-keys/{SIGNING_KEY_ID}
    func getUrlSigningKeyWithResponse(
        SIGNINGKEYID: String
    ) async throws -> (SigningKeyResponse, HTTPURLResponse) {
        return try await self.getUrlSigningKeyWithResponse(SIGNINGKEYID: SIGNINGKEYID, options: RequestOptions())
    }

    /// DELETE /video/v1/signing-keys/{SIGNING_KEY_ID}
    func deleteUrlSigningKey(
        SIGNINGKEYID: String
    ) async throws {
        try await self.deleteUrlSigningKey(SIGNINGKEYID: SIGNINGKEYID, options: RequestOptions())
    }

    /// DELETE /video/v1/signing-keys/{SIGNING_KEY_ID}
    func deleteUrlSigningKeyWithResponse(
        SIGNINGKEYID: String
    ) async throws -> HTTPURLResponse {
        return try await self.deleteUrlSigningKeyWithResponse(SIGNINGKEYID: SIGNINGKEYID, options: RequestOptions())
    }
}
