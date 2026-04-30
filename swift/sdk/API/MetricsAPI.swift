import Foundation

public protocol MetricsAPI {
    /// GET /data/v1/metrics/{METRIC_ID}/breakdown
    func listBreakdownValues(
        METRICID: ListBreakdownValues_Param_METRICID,
        groupBy: ListBreakdownValues_Param_GroupBy?,
        measurement: ListBreakdownValues_Param_Measurement?,
        filters]: [String]?,
        metricFilters]: [String]?,
        limit: Int32?,
        page: Int32?,
        orderBy: ListBreakdownValues_Param_OrderBy?,
        orderDirection: ListBreakdownValues_Param_OrderDirection?,
        timeframe]: [String]?,
        options: RequestOptions
    ) async throws -> ListBreakdownValuesResponse

    /// GET /data/v1/metrics/{METRIC_ID}/breakdown
    func listBreakdownValuesWithResponse(
        METRICID: ListBreakdownValues_Param_METRICID,
        groupBy: ListBreakdownValues_Param_GroupBy?,
        measurement: ListBreakdownValues_Param_Measurement?,
        filters]: [String]?,
        metricFilters]: [String]?,
        limit: Int32?,
        page: Int32?,
        orderBy: ListBreakdownValues_Param_OrderBy?,
        orderDirection: ListBreakdownValues_Param_OrderDirection?,
        timeframe]: [String]?,
        options: RequestOptions
    ) async throws -> (ListBreakdownValuesResponse, HTTPURLResponse)

    /// GET /data/v1/metrics/{METRIC_ID}/overall
    func getOverallValues(
        METRICID: GetOverallValues_Param_METRICID,
        timeframe]: [String]?,
        filters]: [String]?,
        metricFilters]: [String]?,
        measurement: GetOverallValues_Param_Measurement?,
        options: RequestOptions
    ) async throws -> GetOverallValuesResponse

    /// GET /data/v1/metrics/{METRIC_ID}/overall
    func getOverallValuesWithResponse(
        METRICID: GetOverallValues_Param_METRICID,
        timeframe]: [String]?,
        filters]: [String]?,
        metricFilters]: [String]?,
        measurement: GetOverallValues_Param_Measurement?,
        options: RequestOptions
    ) async throws -> (GetOverallValuesResponse, HTTPURLResponse)

    /// GET /data/v1/metrics/{METRIC_ID}/insights
    func listInsights(
        METRICID: ListInsights_Param_METRICID,
        measurement: ListInsights_Param_Measurement?,
        orderDirection: ListInsights_Param_OrderDirection?,
        timeframe]: [String]?,
        filters]: [String]?,
        metricFilters]: [String]?,
        options: RequestOptions
    ) async throws -> ListInsightsResponse

    /// GET /data/v1/metrics/{METRIC_ID}/insights
    func listInsightsWithResponse(
        METRICID: ListInsights_Param_METRICID,
        measurement: ListInsights_Param_Measurement?,
        orderDirection: ListInsights_Param_OrderDirection?,
        timeframe]: [String]?,
        filters]: [String]?,
        metricFilters]: [String]?,
        options: RequestOptions
    ) async throws -> (ListInsightsResponse, HTTPURLResponse)

    /// GET /data/v1/metrics/{METRIC_ID}/timeseries
    func getMetricTimeseriesData(
        METRICID: GetMetricTimeseriesData_Param_METRICID,
        timeframe]: [String]?,
        filters]: [String]?,
        metricFilters]: [String]?,
        measurement: GetMetricTimeseriesData_Param_Measurement?,
        orderDirection: GetMetricTimeseriesData_Param_OrderDirection?,
        groupBy: GetMetricTimeseriesData_Param_GroupBy?,
        options: RequestOptions
    ) async throws -> GetMetricTimeseriesDataResponse

    /// GET /data/v1/metrics/{METRIC_ID}/timeseries
    func getMetricTimeseriesDataWithResponse(
        METRICID: GetMetricTimeseriesData_Param_METRICID,
        timeframe]: [String]?,
        filters]: [String]?,
        metricFilters]: [String]?,
        measurement: GetMetricTimeseriesData_Param_Measurement?,
        orderDirection: GetMetricTimeseriesData_Param_OrderDirection?,
        groupBy: GetMetricTimeseriesData_Param_GroupBy?,
        options: RequestOptions
    ) async throws -> (GetMetricTimeseriesDataResponse, HTTPURLResponse)

    /// GET /data/v1/metrics/comparison
    func listAllMetricValues(
        timeframe]: [String]?,
        filters]: [String]?,
        metricFilters]: [String]?,
        dimension: ListAllMetricValues_Param_Dimension?,
        value: String?,
        options: RequestOptions
    ) async throws -> ListAllMetricValuesResponse

    /// GET /data/v1/metrics/comparison
    func listAllMetricValuesWithResponse(
        timeframe]: [String]?,
        filters]: [String]?,
        metricFilters]: [String]?,
        dimension: ListAllMetricValues_Param_Dimension?,
        value: String?,
        options: RequestOptions
    ) async throws -> (ListAllMetricValuesResponse, HTTPURLResponse)
}
