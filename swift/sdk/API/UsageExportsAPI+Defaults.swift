import Foundation

public extension UsageExportsAPI {
    /// GET /system/v1/usage/exports
    func listUsageExports(
        limit: Int32? = nil,
        page: Int32? = nil,
        timeframe]: [String]? = nil,
        downloadUrlTtl: Int? = nil
    ) async throws -> ListUsageExportsResponse {
        return try await self.listUsageExports(limit: limit, page: page, timeframe]: timeframe], downloadUrlTtl: downloadUrlTtl, options: RequestOptions())
    }

    /// GET /system/v1/usage/exports
    func listUsageExportsWithResponse(
        limit: Int32? = nil,
        page: Int32? = nil,
        timeframe]: [String]? = nil,
        downloadUrlTtl: Int? = nil
    ) async throws -> (ListUsageExportsResponse, HTTPURLResponse) {
        return try await self.listUsageExportsWithResponse(limit: limit, page: page, timeframe]: timeframe], downloadUrlTtl: downloadUrlTtl, options: RequestOptions())
    }
}
