import Foundation

public extension ViewAndViewerCountsAPI {
    /// GET /counts
    func getEngagementCounts(
        TOKEN: String? = nil
    ) async throws -> StatsCountsResponse {
        return try await self.getEngagementCounts(TOKEN: TOKEN, options: RequestOptions())
    }

    /// GET /counts
    func getEngagementCountsWithResponse(
        TOKEN: String? = nil
    ) async throws -> (StatsCountsResponse, HTTPURLResponse) {
        return try await self.getEngagementCountsWithResponse(TOKEN: TOKEN, options: RequestOptions())
    }
}
