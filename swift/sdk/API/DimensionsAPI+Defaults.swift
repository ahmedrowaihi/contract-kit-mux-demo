import Foundation

public extension DimensionsAPI {
    /// GET /data/v1/dimensions
    func listDimensions() async throws -> ListDimensionsResponse {
        return try await self.listDimensions(options: RequestOptions())
    }

    /// GET /data/v1/dimensions
    func listDimensionsWithResponse() async throws -> (ListDimensionsResponse, HTTPURLResponse) {
        return try await self.listDimensionsWithResponse(options: RequestOptions())
    }

    /// GET /data/v1/dimensions/{DIMENSION_ID}
    func listDimensionValues(
        DIMENSIONID: String,
        limit: Int32? = nil,
        page: Int32? = nil,
        filters]: [String]? = nil,
        metricFilters]: [String]? = nil,
        timeframe]: [String]? = nil
    ) async throws -> ListDimensionValuesResponse {
        return try await self.listDimensionValues(DIMENSIONID: DIMENSIONID, limit: limit, page: page, filters]: filters], metricFilters]: metricFilters], timeframe]: timeframe], options: RequestOptions())
    }

    /// GET /data/v1/dimensions/{DIMENSION_ID}
    func listDimensionValuesWithResponse(
        DIMENSIONID: String,
        limit: Int32? = nil,
        page: Int32? = nil,
        filters]: [String]? = nil,
        metricFilters]: [String]? = nil,
        timeframe]: [String]? = nil
    ) async throws -> (ListDimensionValuesResponse, HTTPURLResponse) {
        return try await self.listDimensionValuesWithResponse(DIMENSIONID: DIMENSIONID, limit: limit, page: page, filters]: filters], metricFilters]: metricFilters], timeframe]: timeframe], options: RequestOptions())
    }

    /// GET /data/v1/dimensions/{DIMENSION_ID}/elements
    func listDimensionElements(
        DIMENSIONID: String,
        limit: Int32? = nil,
        page: Int32? = nil,
        filters]: [String]? = nil,
        metricFilters]: [String]? = nil,
        timeframe]: [String]? = nil,
        orderBy: ListDimensionElements_Param_OrderBy? = nil,
        orderDirection: ListDimensionElements_Param_OrderDirection? = nil
    ) async throws -> ListDimensionValuesResponse {
        return try await self.listDimensionElements(DIMENSIONID: DIMENSIONID, limit: limit, page: page, filters]: filters], metricFilters]: metricFilters], timeframe]: timeframe], orderBy: orderBy, orderDirection: orderDirection, options: RequestOptions())
    }

    /// GET /data/v1/dimensions/{DIMENSION_ID}/elements
    func listDimensionElementsWithResponse(
        DIMENSIONID: String,
        limit: Int32? = nil,
        page: Int32? = nil,
        filters]: [String]? = nil,
        metricFilters]: [String]? = nil,
        timeframe]: [String]? = nil,
        orderBy: ListDimensionElements_Param_OrderBy? = nil,
        orderDirection: ListDimensionElements_Param_OrderDirection? = nil
    ) async throws -> (ListDimensionValuesResponse, HTTPURLResponse) {
        return try await self.listDimensionElementsWithResponse(DIMENSIONID: DIMENSIONID, limit: limit, page: page, filters]: filters], metricFilters]: metricFilters], timeframe]: timeframe], orderBy: orderBy, orderDirection: orderDirection, options: RequestOptions())
    }
}
