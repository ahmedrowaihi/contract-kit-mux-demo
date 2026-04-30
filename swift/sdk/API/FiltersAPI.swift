import Foundation

public protocol FiltersAPI {
    /// GET /data/v1/filters
    func listFilters(
        options: RequestOptions
    ) async throws -> ListFiltersResponse

    /// GET /data/v1/filters
    func listFiltersWithResponse(
        options: RequestOptions
    ) async throws -> (ListFiltersResponse, HTTPURLResponse)

    /// GET /data/v1/filters/{FILTER_ID}
    func listFilterValues(
        FILTERID: String,
        limit: Int32?,
        page: Int32?,
        filters]: [String]?,
        timeframe]: [String]?,
        options: RequestOptions
    ) async throws -> ListFilterValuesResponse

    /// GET /data/v1/filters/{FILTER_ID}
    func listFilterValuesWithResponse(
        FILTERID: String,
        limit: Int32?,
        page: Int32?,
        filters]: [String]?,
        timeframe]: [String]?,
        options: RequestOptions
    ) async throws -> (ListFilterValuesResponse, HTTPURLResponse)
}
