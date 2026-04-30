import Foundation

public protocol MonitoringAPI {
    /// GET /data/v1/monitoring/dimensions
    func listMonitoringDimensions(
        options: RequestOptions
    ) async throws -> ListMonitoringDimensionsResponse

    /// GET /data/v1/monitoring/dimensions
    func listMonitoringDimensionsWithResponse(
        options: RequestOptions
    ) async throws -> (ListMonitoringDimensionsResponse, HTTPURLResponse)

    /// GET /data/v1/monitoring/metrics
    func listMonitoringMetrics(
        options: RequestOptions
    ) async throws -> ListMonitoringMetricsResponse

    /// GET /data/v1/monitoring/metrics
    func listMonitoringMetricsWithResponse(
        options: RequestOptions
    ) async throws -> (ListMonitoringMetricsResponse, HTTPURLResponse)

    /// GET /data/v1/monitoring/metrics/{MONITORING_METRIC_ID}/breakdown
    func getMonitoringBreakdown(
        MONITORINGMETRICID: GetMonitoringBreakdown_Param_MONITORINGMETRICID,
        dimension: GetMonitoringBreakdown_Param_Dimension?,
        timestamp: Int32?,
        filters]: [String]?,
        orderBy: GetMonitoringBreakdown_Param_OrderBy?,
        orderDirection: GetMonitoringBreakdown_Param_OrderDirection?,
        options: RequestOptions
    ) async throws -> GetMonitoringBreakdownResponse

    /// GET /data/v1/monitoring/metrics/{MONITORING_METRIC_ID}/breakdown
    func getMonitoringBreakdownWithResponse(
        MONITORINGMETRICID: GetMonitoringBreakdown_Param_MONITORINGMETRICID,
        dimension: GetMonitoringBreakdown_Param_Dimension?,
        timestamp: Int32?,
        filters]: [String]?,
        orderBy: GetMonitoringBreakdown_Param_OrderBy?,
        orderDirection: GetMonitoringBreakdown_Param_OrderDirection?,
        options: RequestOptions
    ) async throws -> (GetMonitoringBreakdownResponse, HTTPURLResponse)

    /// GET /data/v1/monitoring/metrics/{MONITORING_METRIC_ID}/breakdown-timeseries
    func getMonitoringBreakdownTimeseries(
        MONITORINGMETRICID: GetMonitoringBreakdownTimeseries_Param_MONITORINGMETRICID,
        dimension: GetMonitoringBreakdownTimeseries_Param_Dimension?,
        timeframe]: [String]?,
        filters]: [String]?,
        limit: Int32?,
        orderBy: GetMonitoringBreakdownTimeseries_Param_OrderBy?,
        orderDirection: GetMonitoringBreakdownTimeseries_Param_OrderDirection?,
        options: RequestOptions
    ) async throws -> GetMonitoringBreakdownTimeseriesResponse

    /// GET /data/v1/monitoring/metrics/{MONITORING_METRIC_ID}/breakdown-timeseries
    func getMonitoringBreakdownTimeseriesWithResponse(
        MONITORINGMETRICID: GetMonitoringBreakdownTimeseries_Param_MONITORINGMETRICID,
        dimension: GetMonitoringBreakdownTimeseries_Param_Dimension?,
        timeframe]: [String]?,
        filters]: [String]?,
        limit: Int32?,
        orderBy: GetMonitoringBreakdownTimeseries_Param_OrderBy?,
        orderDirection: GetMonitoringBreakdownTimeseries_Param_OrderDirection?,
        options: RequestOptions
    ) async throws -> (GetMonitoringBreakdownTimeseriesResponse, HTTPURLResponse)

    /// GET /data/v1/monitoring/metrics/{MONITORING_HISTOGRAM_METRIC_ID}/histogram-timeseries
    func getMonitoringHistogramTimeseries(
        MONITORINGHISTOGRAMMETRICID: GetMonitoringHistogramTimeseries_Param_MONITORINGHISTOGRAMMETRICID,
        filters]: [String]?,
        options: RequestOptions
    ) async throws -> GetMonitoringHistogramTimeseriesResponse

    /// GET /data/v1/monitoring/metrics/{MONITORING_HISTOGRAM_METRIC_ID}/histogram-timeseries
    func getMonitoringHistogramTimeseriesWithResponse(
        MONITORINGHISTOGRAMMETRICID: GetMonitoringHistogramTimeseries_Param_MONITORINGHISTOGRAMMETRICID,
        filters]: [String]?,
        options: RequestOptions
    ) async throws -> (GetMonitoringHistogramTimeseriesResponse, HTTPURLResponse)

    /// GET /data/v1/monitoring/metrics/{MONITORING_METRIC_ID}/timeseries
    func getMonitoringTimeseries(
        MONITORINGMETRICID: GetMonitoringTimeseries_Param_MONITORINGMETRICID,
        filters]: [String]?,
        timestamp: Int32?,
        options: RequestOptions
    ) async throws -> GetMonitoringTimeseriesResponse

    /// GET /data/v1/monitoring/metrics/{MONITORING_METRIC_ID}/timeseries
    func getMonitoringTimeseriesWithResponse(
        MONITORINGMETRICID: GetMonitoringTimeseries_Param_MONITORINGMETRICID,
        filters]: [String]?,
        timestamp: Int32?,
        options: RequestOptions
    ) async throws -> (GetMonitoringTimeseriesResponse, HTTPURLResponse)
}
