import Foundation

public protocol ViewAndViewerCountsAPI {
    /// GET /counts
    func getEngagementCounts(
        TOKEN: String?,
        options: RequestOptions
    ) async throws -> StatsCountsResponse

    /// GET /counts
    func getEngagementCountsWithResponse(
        TOKEN: String?,
        options: RequestOptions
    ) async throws -> (StatsCountsResponse, HTTPURLResponse)
}
