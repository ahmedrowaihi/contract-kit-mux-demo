import Foundation

public protocol ErrorsAPI {
    /// GET /data/v1/errors
    func listErrors(
        filters]: [String]?,
        metricFilters]: [String]?,
        timeframe]: [String]?,
        options: RequestOptions
    ) async throws -> ListErrorsResponse

    /// GET /data/v1/errors
    func listErrorsWithResponse(
        filters]: [String]?,
        metricFilters]: [String]?,
        timeframe]: [String]?,
        options: RequestOptions
    ) async throws -> (ListErrorsResponse, HTTPURLResponse)
}
