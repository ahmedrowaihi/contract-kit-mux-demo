import Foundation

public protocol UtilitiesAPI {
    /// GET /system/v1/whoami
    func getWhoami(
        options: RequestOptions
    ) async throws -> WhoAmIResponse

    /// GET /system/v1/whoami
    func getWhoamiWithResponse(
        options: RequestOptions
    ) async throws -> (WhoAmIResponse, HTTPURLResponse)
}
