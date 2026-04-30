import Foundation

public extension ErrorsAPI {
    /// GET /data/v1/errors
    func listErrors(
        filters]: [String]? = nil,
        metricFilters]: [String]? = nil,
        timeframe]: [String]? = nil
    ) async throws -> ListErrorsResponse {
        return try await self.listErrors(filters]: filters], metricFilters]: metricFilters], timeframe]: timeframe], options: RequestOptions())
    }

    /// GET /data/v1/errors
    func listErrorsWithResponse(
        filters]: [String]? = nil,
        metricFilters]: [String]? = nil,
        timeframe]: [String]? = nil
    ) async throws -> (ListErrorsResponse, HTTPURLResponse) {
        return try await self.listErrorsWithResponse(filters]: filters], metricFilters]: metricFilters], timeframe]: timeframe], options: RequestOptions())
    }
}
