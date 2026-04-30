import Foundation

public extension FiltersAPI {
    /// GET /data/v1/filters
    func listFilters() async throws -> ListFiltersResponse {
        return try await self.listFilters(options: RequestOptions())
    }

    /// GET /data/v1/filters
    func listFiltersWithResponse() async throws -> (ListFiltersResponse, HTTPURLResponse) {
        return try await self.listFiltersWithResponse(options: RequestOptions())
    }

    /// GET /data/v1/filters/{FILTER_ID}
    func listFilterValues(
        FILTERID: String,
        limit: Int32? = nil,
        page: Int32? = nil,
        filters]: [String]? = nil,
        timeframe]: [String]? = nil
    ) async throws -> ListFilterValuesResponse {
        return try await self.listFilterValues(FILTERID: FILTERID, limit: limit, page: page, filters]: filters], timeframe]: timeframe], options: RequestOptions())
    }

    /// GET /data/v1/filters/{FILTER_ID}
    func listFilterValuesWithResponse(
        FILTERID: String,
        limit: Int32? = nil,
        page: Int32? = nil,
        filters]: [String]? = nil,
        timeframe]: [String]? = nil
    ) async throws -> (ListFilterValuesResponse, HTTPURLResponse) {
        return try await self.listFilterValuesWithResponse(FILTERID: FILTERID, limit: limit, page: page, filters]: filters], timeframe]: timeframe], options: RequestOptions())
    }
}
