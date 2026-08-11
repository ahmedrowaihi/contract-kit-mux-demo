import Foundation

public protocol UsageExportsAPI {
    /// GET /system/v1/usage/exports
    func listUsageExports(
        limit: Int32?,
        page: Int32?,
        timeframe]: [String]?,
        downloadUrlTtl: Int?,
        options: RequestOptions
    ) async throws -> ListUsageExportsResponse

    /// GET /system/v1/usage/exports
    func listUsageExportsWithResponse(
        limit: Int32?,
        page: Int32?,
        timeframe]: [String]?,
        downloadUrlTtl: Int?,
        options: RequestOptions
    ) async throws -> (ListUsageExportsResponse, HTTPURLResponse)
}
