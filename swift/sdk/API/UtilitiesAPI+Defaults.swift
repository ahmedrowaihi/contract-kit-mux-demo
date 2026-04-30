import Foundation

public extension UtilitiesAPI {
    /// GET /system/v1/whoami
    func getWhoami() async throws -> WhoAmIResponse {
        return try await self.getWhoami(options: RequestOptions())
    }

    /// GET /system/v1/whoami
    func getWhoamiWithResponse() async throws -> (WhoAmIResponse, HTTPURLResponse) {
        return try await self.getWhoamiWithResponse(options: RequestOptions())
    }
}
