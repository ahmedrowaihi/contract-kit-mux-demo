import Foundation

public protocol URLSigningKeysAPI {
    /// GET /video/v1/signing-keys
    func listUrlSigningKeys(
        limit: Int32?,
        page: Int32?,
        options: RequestOptions
    ) async throws -> ListSigningKeysResponse

    /// GET /video/v1/signing-keys
    func listUrlSigningKeysWithResponse(
        limit: Int32?,
        page: Int32?,
        options: RequestOptions
    ) async throws -> (ListSigningKeysResponse, HTTPURLResponse)

    /// POST /video/v1/signing-keys
    func createUrlSigningKey(
        options: RequestOptions
    ) async throws -> SigningKeyCreateResponse

    /// POST /video/v1/signing-keys
    func createUrlSigningKeyWithResponse(
        options: RequestOptions
    ) async throws -> (SigningKeyCreateResponse, HTTPURLResponse)

    /// GET /video/v1/signing-keys/{SIGNING_KEY_ID}
    func getUrlSigningKey(
        SIGNINGKEYID: String,
        options: RequestOptions
    ) async throws -> SigningKeyResponse

    /// GET /video/v1/signing-keys/{SIGNING_KEY_ID}
    func getUrlSigningKeyWithResponse(
        SIGNINGKEYID: String,
        options: RequestOptions
    ) async throws -> (SigningKeyResponse, HTTPURLResponse)

    /// DELETE /video/v1/signing-keys/{SIGNING_KEY_ID}
    func deleteUrlSigningKey(
        SIGNINGKEYID: String,
        options: RequestOptions
    ) async throws

    /// DELETE /video/v1/signing-keys/{SIGNING_KEY_ID}
    func deleteUrlSigningKeyWithResponse(
        SIGNINGKEYID: String,
        options: RequestOptions
    ) async throws -> HTTPURLResponse
}
