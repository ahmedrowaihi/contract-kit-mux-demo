import Foundation

public protocol RealTimeAPI {
    /// GET /data/v1/realtime/dimensions
    func listRealtimeDimensions(
        options: RequestOptions
    ) async throws -> ListRealTimeDimensionsResponse

    /// GET /data/v1/realtime/dimensions
    func listRealtimeDimensionsWithResponse(
        options: RequestOptions
    ) async throws -> (ListRealTimeDimensionsResponse, HTTPURLResponse)

    /// GET /data/v1/realtime/metrics
    func listRealtimeMetrics(
        options: RequestOptions
    ) async throws -> ListRealTimeMetricsResponse

    /// GET /data/v1/realtime/metrics
    func listRealtimeMetricsWithResponse(
        options: RequestOptions
    ) async throws -> (ListRealTimeMetricsResponse, HTTPURLResponse)

    /// GET /data/v1/realtime/metrics/{REALTIME_METRIC_ID}/breakdown
    func getRealtimeBreakdown(
        REALTIMEMETRICID: GetRealtimeBreakdown_Param_REALTIMEMETRICID,
        dimension: GetRealtimeBreakdown_Param_Dimension?,
        timestamp: Int32?,
        filters]: [String]?,
        orderBy: GetRealtimeBreakdown_Param_OrderBy?,
        orderDirection: GetRealtimeBreakdown_Param_OrderDirection?,
        options: RequestOptions
    ) async throws -> GetRealTimeBreakdownResponse

    /// GET /data/v1/realtime/metrics/{REALTIME_METRIC_ID}/breakdown
    func getRealtimeBreakdownWithResponse(
        REALTIMEMETRICID: GetRealtimeBreakdown_Param_REALTIMEMETRICID,
        dimension: GetRealtimeBreakdown_Param_Dimension?,
        timestamp: Int32?,
        filters]: [String]?,
        orderBy: GetRealtimeBreakdown_Param_OrderBy?,
        orderDirection: GetRealtimeBreakdown_Param_OrderDirection?,
        options: RequestOptions
    ) async throws -> (GetRealTimeBreakdownResponse, HTTPURLResponse)

    /// GET /data/v1/realtime/metrics/{REALTIME_HISTOGRAM_METRIC_ID}/histogram-timeseries
    func getRealtimeHistogramTimeseries(
        REALTIMEHISTOGRAMMETRICID: GetRealtimeHistogramTimeseries_Param_REALTIMEHISTOGRAMMETRICID,
        filters]: [String]?,
        options: RequestOptions
    ) async throws -> GetRealTimeHistogramTimeseriesResponse

    /// GET /data/v1/realtime/metrics/{REALTIME_HISTOGRAM_METRIC_ID}/histogram-timeseries
    func getRealtimeHistogramTimeseriesWithResponse(
        REALTIMEHISTOGRAMMETRICID: GetRealtimeHistogramTimeseries_Param_REALTIMEHISTOGRAMMETRICID,
        filters]: [String]?,
        options: RequestOptions
    ) async throws -> (GetRealTimeHistogramTimeseriesResponse, HTTPURLResponse)

    /// GET /data/v1/realtime/metrics/{REALTIME_METRIC_ID}/timeseries
    func getRealtimeTimeseries(
        REALTIMEMETRICID: GetRealtimeTimeseries_Param_REALTIMEMETRICID,
        filters]: [String]?,
        timestamp: Int32?,
        options: RequestOptions
    ) async throws -> GetRealTimeTimeseriesResponse

    /// GET /data/v1/realtime/metrics/{REALTIME_METRIC_ID}/timeseries
    func getRealtimeTimeseriesWithResponse(
        REALTIMEMETRICID: GetRealtimeTimeseries_Param_REALTIMEMETRICID,
        filters]: [String]?,
        timestamp: Int32?,
        options: RequestOptions
    ) async throws -> (GetRealTimeTimeseriesResponse, HTTPURLResponse)
}
