import Foundation

public protocol SigningKeysAPI {
    /// GET /system/v1/signing-keys
    func listSigningKeys(
        limit: Int32?,
        page: Int32?,
        options: RequestOptions
    ) async throws -> ListSigningKeysResponse

    /// GET /system/v1/signing-keys
    func listSigningKeysWithResponse(
        limit: Int32?,
        page: Int32?,
        options: RequestOptions
    ) async throws -> (ListSigningKeysResponse, HTTPURLResponse)

    /// POST /system/v1/signing-keys
    func createSigningKey(
        options: RequestOptions
    ) async throws -> SigningKeyResponse

    /// POST /system/v1/signing-keys
    func createSigningKeyWithResponse(
        options: RequestOptions
    ) async throws -> (SigningKeyResponse, HTTPURLResponse)

    /// GET /system/v1/signing-keys/{SIGNING_KEY_ID}
    func getSigningKey(
        SIGNINGKEYID: String,
        options: RequestOptions
    ) async throws -> SigningKeyResponse

    /// GET /system/v1/signing-keys/{SIGNING_KEY_ID}
    func getSigningKeyWithResponse(
        SIGNINGKEYID: String,
        options: RequestOptions
    ) async throws -> (SigningKeyResponse, HTTPURLResponse)

    /// DELETE /system/v1/signing-keys/{SIGNING_KEY_ID}
    func deleteSigningKey(
        SIGNINGKEYID: String,
        options: RequestOptions
    ) async throws

    /// DELETE /system/v1/signing-keys/{SIGNING_KEY_ID}
    func deleteSigningKeyWithResponse(
        SIGNINGKEYID: String,
        options: RequestOptions
    ) async throws -> HTTPURLResponse
}
