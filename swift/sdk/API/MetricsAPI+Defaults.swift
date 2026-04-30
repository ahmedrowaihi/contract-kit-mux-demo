import Foundation

public extension MetricsAPI {
    /// GET /data/v1/metrics/{METRIC_ID}/breakdown
    func listBreakdownValues(
        METRICID: ListBreakdownValues_Param_METRICID,
        groupBy: ListBreakdownValues_Param_GroupBy? = nil,
        measurement: ListBreakdownValues_Param_Measurement? = nil,
        filters]: [String]? = nil,
        metricFilters]: [String]? = nil,
        limit: Int32? = nil,
        page: Int32? = nil,
        orderBy: ListBreakdownValues_Param_OrderBy? = nil,
        orderDirection: ListBreakdownValues_Param_OrderDirection? = nil,
        timeframe]: [String]? = nil
    ) async throws -> ListBreakdownValuesResponse {
        return try await self.listBreakdownValues(METRICID: METRICID, groupBy: groupBy, measurement: measurement, filters]: filters], metricFilters]: metricFilters], limit: limit, page: page, orderBy: orderBy, orderDirection: orderDirection, timeframe]: timeframe], options: RequestOptions())
    }

    /// GET /data/v1/metrics/{METRIC_ID}/breakdown
    func listBreakdownValuesWithResponse(
        METRICID: ListBreakdownValues_Param_METRICID,
        groupBy: ListBreakdownValues_Param_GroupBy? = nil,
        measurement: ListBreakdownValues_Param_Measurement? = nil,
        filters]: [String]? = nil,
        metricFilters]: [String]? = nil,
        limit: Int32? = nil,
        page: Int32? = nil,
        orderBy: ListBreakdownValues_Param_OrderBy? = nil,
        orderDirection: ListBreakdownValues_Param_OrderDirection? = nil,
        timeframe]: [String]? = nil
    ) async throws -> (ListBreakdownValuesResponse, HTTPURLResponse) {
        return try await self.listBreakdownValuesWithResponse(METRICID: METRICID, groupBy: groupBy, measurement: measurement, filters]: filters], metricFilters]: metricFilters], limit: limit, page: page, orderBy: orderBy, orderDirection: orderDirection, timeframe]: timeframe], options: RequestOptions())
    }

    /// GET /data/v1/metrics/{METRIC_ID}/overall
    func getOverallValues(
        METRICID: GetOverallValues_Param_METRICID,
        timeframe]: [String]? = nil,
        filters]: [String]? = nil,
        metricFilters]: [String]? = nil,
        measurement: GetOverallValues_Param_Measurement? = nil
    ) async throws -> GetOverallValuesResponse {
        return try await self.getOverallValues(METRICID: METRICID, timeframe]: timeframe], filters]: filters], metricFilters]: metricFilters], measurement: measurement, options: RequestOptions())
    }

    /// GET /data/v1/metrics/{METRIC_ID}/overall
    func getOverallValuesWithResponse(
        METRICID: GetOverallValues_Param_METRICID,
        timeframe]: [String]? = nil,
        filters]: [String]? = nil,
        metricFilters]: [String]? = nil,
        measurement: GetOverallValues_Param_Measurement? = nil
    ) async throws -> (GetOverallValuesResponse, HTTPURLResponse) {
        return try await self.getOverallValuesWithResponse(METRICID: METRICID, timeframe]: timeframe], filters]: filters], metricFilters]: metricFilters], measurement: measurement, options: RequestOptions())
    }

    /// GET /data/v1/metrics/{METRIC_ID}/insights
    func listInsights(
        METRICID: ListInsights_Param_METRICID,
        measurement: ListInsights_Param_Measurement? = nil,
        orderDirection: ListInsights_Param_OrderDirection? = nil,
        timeframe]: [String]? = nil,
        filters]: [String]? = nil,
        metricFilters]: [String]? = nil
    ) async throws -> ListInsightsResponse {
        return try await self.listInsights(METRICID: METRICID, measurement: measurement, orderDirection: orderDirection, timeframe]: timeframe], filters]: filters], metricFilters]: metricFilters], options: RequestOptions())
    }

    /// GET /data/v1/metrics/{METRIC_ID}/insights
    func listInsightsWithResponse(
        METRICID: ListInsights_Param_METRICID,
        measurement: ListInsights_Param_Measurement? = nil,
        orderDirection: ListInsights_Param_OrderDirection? = nil,
        timeframe]: [String]? = nil,
        filters]: [String]? = nil,
        metricFilters]: [String]? = nil
    ) async throws -> (ListInsightsResponse, HTTPURLResponse) {
        return try await self.listInsightsWithResponse(METRICID: METRICID, measurement: measurement, orderDirection: orderDirection, timeframe]: timeframe], filters]: filters], metricFilters]: metricFilters], options: RequestOptions())
    }

    /// GET /data/v1/metrics/{METRIC_ID}/timeseries
    func getMetricTimeseriesData(
        METRICID: GetMetricTimeseriesData_Param_METRICID,
        timeframe]: [String]? = nil,
        filters]: [String]? = nil,
        metricFilters]: [String]? = nil,
        measurement: GetMetricTimeseriesData_Param_Measurement? = nil,
        orderDirection: GetMetricTimeseriesData_Param_OrderDirection? = nil,
        groupBy: GetMetricTimeseriesData_Param_GroupBy? = nil
    ) async throws -> GetMetricTimeseriesDataResponse {
        return try await self.getMetricTimeseriesData(METRICID: METRICID, timeframe]: timeframe], filters]: filters], metricFilters]: metricFilters], measurement: measurement, orderDirection: orderDirection, groupBy: groupBy, options: RequestOptions())
    }

    /// GET /data/v1/metrics/{METRIC_ID}/timeseries
    func getMetricTimeseriesDataWithResponse(
        METRICID: GetMetricTimeseriesData_Param_METRICID,
        timeframe]: [String]? = nil,
        filters]: [String]? = nil,
        metricFilters]: [String]? = nil,
        measurement: GetMetricTimeseriesData_Param_Measurement? = nil,
        orderDirection: GetMetricTimeseriesData_Param_OrderDirection? = nil,
        groupBy: GetMetricTimeseriesData_Param_GroupBy? = nil
    ) async throws -> (GetMetricTimeseriesDataResponse, HTTPURLResponse) {
        return try await self.getMetricTimeseriesDataWithResponse(METRICID: METRICID, timeframe]: timeframe], filters]: filters], metricFilters]: metricFilters], measurement: measurement, orderDirection: orderDirection, groupBy: groupBy, options: RequestOptions())
    }

    /// GET /data/v1/metrics/comparison
    func listAllMetricValues(
        timeframe]: [String]? = nil,
        filters]: [String]? = nil,
        metricFilters]: [String]? = nil,
        dimension: ListAllMetricValues_Param_Dimension? = nil,
        value: String? = nil
    ) async throws -> ListAllMetricValuesResponse {
        return try await self.listAllMetricValues(timeframe]: timeframe], filters]: filters], metricFilters]: metricFilters], dimension: dimension, value: value, options: RequestOptions())
    }

    /// GET /data/v1/metrics/comparison
    func listAllMetricValuesWithResponse(
        timeframe]: [String]? = nil,
        filters]: [String]? = nil,
        metricFilters]: [String]? = nil,
        dimension: ListAllMetricValues_Param_Dimension? = nil,
        value: String? = nil
    ) async throws -> (ListAllMetricValuesResponse, HTTPURLResponse) {
        return try await self.listAllMetricValuesWithResponse(timeframe]: timeframe], filters]: filters], metricFilters]: metricFilters], dimension: dimension, value: value, options: RequestOptions())
    }
}
