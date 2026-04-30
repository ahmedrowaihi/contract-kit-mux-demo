import Foundation

public protocol DimensionsAPI {
    /// GET /data/v1/dimensions
    func listDimensions(
        options: RequestOptions
    ) async throws -> ListDimensionsResponse

    /// GET /data/v1/dimensions
    func listDimensionsWithResponse(
        options: RequestOptions
    ) async throws -> (ListDimensionsResponse, HTTPURLResponse)

    /// GET /data/v1/dimensions/{DIMENSION_ID}
    func listDimensionValues(
        DIMENSIONID: String,
        limit: Int32?,
        page: Int32?,
        filters]: [String]?,
        metricFilters]: [String]?,
        timeframe]: [String]?,
        options: RequestOptions
    ) async throws -> ListDimensionValuesResponse

    /// GET /data/v1/dimensions/{DIMENSION_ID}
    func listDimensionValuesWithResponse(
        DIMENSIONID: String,
        limit: Int32?,
        page: Int32?,
        filters]: [String]?,
        metricFilters]: [String]?,
        timeframe]: [String]?,
        options: RequestOptions
    ) async throws -> (ListDimensionValuesResponse, HTTPURLResponse)

    /// GET /data/v1/dimensions/{DIMENSION_ID}/elements
    func listDimensionElements(
        DIMENSIONID: String,
        limit: Int32?,
        page: Int32?,
        filters]: [String]?,
        metricFilters]: [String]?,
        timeframe]: [String]?,
        orderBy: ListDimensionElements_Param_OrderBy?,
        orderDirection: ListDimensionElements_Param_OrderDirection?,
        options: RequestOptions
    ) async throws -> ListDimensionValuesResponse

    /// GET /data/v1/dimensions/{DIMENSION_ID}/elements
    func listDimensionElementsWithResponse(
        DIMENSIONID: String,
        limit: Int32?,
        page: Int32?,
        filters]: [String]?,
        metricFilters]: [String]?,
        timeframe]: [String]?,
        orderBy: ListDimensionElements_Param_OrderBy?,
        orderDirection: ListDimensionElements_Param_OrderDirection?,
        options: RequestOptions
    ) async throws -> (ListDimensionValuesResponse, HTTPURLResponse)
}
