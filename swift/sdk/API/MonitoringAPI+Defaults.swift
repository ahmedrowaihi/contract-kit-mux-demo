import Foundation

public extension MonitoringAPI {
    /// GET /data/v1/monitoring/dimensions
    func listMonitoringDimensions() async throws -> ListMonitoringDimensionsResponse {
        return try await self.listMonitoringDimensions(options: RequestOptions())
    }

    /// GET /data/v1/monitoring/dimensions
    func listMonitoringDimensionsWithResponse() async throws -> (ListMonitoringDimensionsResponse, HTTPURLResponse) {
        return try await self.listMonitoringDimensionsWithResponse(options: RequestOptions())
    }

    /// GET /data/v1/monitoring/metrics
    func listMonitoringMetrics() async throws -> ListMonitoringMetricsResponse {
        return try await self.listMonitoringMetrics(options: RequestOptions())
    }

    /// GET /data/v1/monitoring/metrics
    func listMonitoringMetricsWithResponse() async throws -> (ListMonitoringMetricsResponse, HTTPURLResponse) {
        return try await self.listMonitoringMetricsWithResponse(options: RequestOptions())
    }

    /// GET /data/v1/monitoring/metrics/{MONITORING_METRIC_ID}/breakdown
    func getMonitoringBreakdown(
        MONITORINGMETRICID: GetMonitoringBreakdown_Param_MONITORINGMETRICID,
        dimension: GetMonitoringBreakdown_Param_Dimension? = nil,
        timestamp: Int32? = nil,
        filters]: [String]? = nil,
        orderBy: GetMonitoringBreakdown_Param_OrderBy? = nil,
        orderDirection: GetMonitoringBreakdown_Param_OrderDirection? = nil
    ) async throws -> GetMonitoringBreakdownResponse {
        return try await self.getMonitoringBreakdown(MONITORINGMETRICID: MONITORINGMETRICID, dimension: dimension, timestamp: timestamp, filters]: filters], orderBy: orderBy, orderDirection: orderDirection, options: RequestOptions())
    }

    /// GET /data/v1/monitoring/metrics/{MONITORING_METRIC_ID}/breakdown
    func getMonitoringBreakdownWithResponse(
        MONITORINGMETRICID: GetMonitoringBreakdown_Param_MONITORINGMETRICID,
        dimension: GetMonitoringBreakdown_Param_Dimension? = nil,
        timestamp: Int32? = nil,
        filters]: [String]? = nil,
        orderBy: GetMonitoringBreakdown_Param_OrderBy? = nil,
        orderDirection: GetMonitoringBreakdown_Param_OrderDirection? = nil
    ) async throws -> (GetMonitoringBreakdownResponse, HTTPURLResponse) {
        return try await self.getMonitoringBreakdownWithResponse(MONITORINGMETRICID: MONITORINGMETRICID, dimension: dimension, timestamp: timestamp, filters]: filters], orderBy: orderBy, orderDirection: orderDirection, options: RequestOptions())
    }

    /// GET /data/v1/monitoring/metrics/{MONITORING_METRIC_ID}/breakdown-timeseries
    func getMonitoringBreakdownTimeseries(
        MONITORINGMETRICID: GetMonitoringBreakdownTimeseries_Param_MONITORINGMETRICID,
        dimension: GetMonitoringBreakdownTimeseries_Param_Dimension? = nil,
        timeframe]: [String]? = nil,
        filters]: [String]? = nil,
        limit: Int32? = nil,
        orderBy: GetMonitoringBreakdownTimeseries_Param_OrderBy? = nil,
        orderDirection: GetMonitoringBreakdownTimeseries_Param_OrderDirection? = nil
    ) async throws -> GetMonitoringBreakdownTimeseriesResponse {
        return try await self.getMonitoringBreakdownTimeseries(MONITORINGMETRICID: MONITORINGMETRICID, dimension: dimension, timeframe]: timeframe], filters]: filters], limit: limit, orderBy: orderBy, orderDirection: orderDirection, options: RequestOptions())
    }

    /// GET /data/v1/monitoring/metrics/{MONITORING_METRIC_ID}/breakdown-timeseries
    func getMonitoringBreakdownTimeseriesWithResponse(
        MONITORINGMETRICID: GetMonitoringBreakdownTimeseries_Param_MONITORINGMETRICID,
        dimension: GetMonitoringBreakdownTimeseries_Param_Dimension? = nil,
        timeframe]: [String]? = nil,
        filters]: [String]? = nil,
        limit: Int32? = nil,
        orderBy: GetMonitoringBreakdownTimeseries_Param_OrderBy? = nil,
        orderDirection: GetMonitoringBreakdownTimeseries_Param_OrderDirection? = nil
    ) async throws -> (GetMonitoringBreakdownTimeseriesResponse, HTTPURLResponse) {
        return try await self.getMonitoringBreakdownTimeseriesWithResponse(MONITORINGMETRICID: MONITORINGMETRICID, dimension: dimension, timeframe]: timeframe], filters]: filters], limit: limit, orderBy: orderBy, orderDirection: orderDirection, options: RequestOptions())
    }

    /// GET /data/v1/monitoring/metrics/{MONITORING_HISTOGRAM_METRIC_ID}/histogram-timeseries
    func getMonitoringHistogramTimeseries(
        MONITORINGHISTOGRAMMETRICID: GetMonitoringHistogramTimeseries_Param_MONITORINGHISTOGRAMMETRICID,
        filters]: [String]? = nil
    ) async throws -> GetMonitoringHistogramTimeseriesResponse {
        return try await self.getMonitoringHistogramTimeseries(MONITORINGHISTOGRAMMETRICID: MONITORINGHISTOGRAMMETRICID, filters]: filters], options: RequestOptions())
    }

    /// GET /data/v1/monitoring/metrics/{MONITORING_HISTOGRAM_METRIC_ID}/histogram-timeseries
    func getMonitoringHistogramTimeseriesWithResponse(
        MONITORINGHISTOGRAMMETRICID: GetMonitoringHistogramTimeseries_Param_MONITORINGHISTOGRAMMETRICID,
        filters]: [String]? = nil
    ) async throws -> (GetMonitoringHistogramTimeseriesResponse, HTTPURLResponse) {
        return try await self.getMonitoringHistogramTimeseriesWithResponse(MONITORINGHISTOGRAMMETRICID: MONITORINGHISTOGRAMMETRICID, filters]: filters], options: RequestOptions())
    }

    /// GET /data/v1/monitoring/metrics/{MONITORING_METRIC_ID}/timeseries
    func getMonitoringTimeseries(
        MONITORINGMETRICID: GetMonitoringTimeseries_Param_MONITORINGMETRICID,
        filters]: [String]? = nil,
        timestamp: Int32? = nil
    ) async throws -> GetMonitoringTimeseriesResponse {
        return try await self.getMonitoringTimeseries(MONITORINGMETRICID: MONITORINGMETRICID, filters]: filters], timestamp: timestamp, options: RequestOptions())
    }

    /// GET /data/v1/monitoring/metrics/{MONITORING_METRIC_ID}/timeseries
    func getMonitoringTimeseriesWithResponse(
        MONITORINGMETRICID: GetMonitoringTimeseries_Param_MONITORINGMETRICID,
        filters]: [String]? = nil,
        timestamp: Int32? = nil
    ) async throws -> (GetMonitoringTimeseriesResponse, HTTPURLResponse) {
        return try await self.getMonitoringTimeseriesWithResponse(MONITORINGMETRICID: MONITORINGMETRICID, filters]: filters], timestamp: timestamp, options: RequestOptions())
    }
}
