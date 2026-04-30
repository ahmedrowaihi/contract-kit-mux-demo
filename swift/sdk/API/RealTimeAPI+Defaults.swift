import Foundation

public extension RealTimeAPI {
    /// GET /data/v1/realtime/dimensions
    func listRealtimeDimensions() async throws -> ListRealTimeDimensionsResponse {
        return try await self.listRealtimeDimensions(options: RequestOptions())
    }

    /// GET /data/v1/realtime/dimensions
    func listRealtimeDimensionsWithResponse() async throws -> (ListRealTimeDimensionsResponse, HTTPURLResponse) {
        return try await self.listRealtimeDimensionsWithResponse(options: RequestOptions())
    }

    /// GET /data/v1/realtime/metrics
    func listRealtimeMetrics() async throws -> ListRealTimeMetricsResponse {
        return try await self.listRealtimeMetrics(options: RequestOptions())
    }

    /// GET /data/v1/realtime/metrics
    func listRealtimeMetricsWithResponse() async throws -> (ListRealTimeMetricsResponse, HTTPURLResponse) {
        return try await self.listRealtimeMetricsWithResponse(options: RequestOptions())
    }

    /// GET /data/v1/realtime/metrics/{REALTIME_METRIC_ID}/breakdown
    func getRealtimeBreakdown(
        REALTIMEMETRICID: GetRealtimeBreakdown_Param_REALTIMEMETRICID,
        dimension: GetRealtimeBreakdown_Param_Dimension? = nil,
        timestamp: Int32? = nil,
        filters]: [String]? = nil,
        orderBy: GetRealtimeBreakdown_Param_OrderBy? = nil,
        orderDirection: GetRealtimeBreakdown_Param_OrderDirection? = nil
    ) async throws -> GetRealTimeBreakdownResponse {
        return try await self.getRealtimeBreakdown(REALTIMEMETRICID: REALTIMEMETRICID, dimension: dimension, timestamp: timestamp, filters]: filters], orderBy: orderBy, orderDirection: orderDirection, options: RequestOptions())
    }

    /// GET /data/v1/realtime/metrics/{REALTIME_METRIC_ID}/breakdown
    func getRealtimeBreakdownWithResponse(
        REALTIMEMETRICID: GetRealtimeBreakdown_Param_REALTIMEMETRICID,
        dimension: GetRealtimeBreakdown_Param_Dimension? = nil,
        timestamp: Int32? = nil,
        filters]: [String]? = nil,
        orderBy: GetRealtimeBreakdown_Param_OrderBy? = nil,
        orderDirection: GetRealtimeBreakdown_Param_OrderDirection? = nil
    ) async throws -> (GetRealTimeBreakdownResponse, HTTPURLResponse) {
        return try await self.getRealtimeBreakdownWithResponse(REALTIMEMETRICID: REALTIMEMETRICID, dimension: dimension, timestamp: timestamp, filters]: filters], orderBy: orderBy, orderDirection: orderDirection, options: RequestOptions())
    }

    /// GET /data/v1/realtime/metrics/{REALTIME_HISTOGRAM_METRIC_ID}/histogram-timeseries
    func getRealtimeHistogramTimeseries(
        REALTIMEHISTOGRAMMETRICID: GetRealtimeHistogramTimeseries_Param_REALTIMEHISTOGRAMMETRICID,
        filters]: [String]? = nil
    ) async throws -> GetRealTimeHistogramTimeseriesResponse {
        return try await self.getRealtimeHistogramTimeseries(REALTIMEHISTOGRAMMETRICID: REALTIMEHISTOGRAMMETRICID, filters]: filters], options: RequestOptions())
    }

    /// GET /data/v1/realtime/metrics/{REALTIME_HISTOGRAM_METRIC_ID}/histogram-timeseries
    func getRealtimeHistogramTimeseriesWithResponse(
        REALTIMEHISTOGRAMMETRICID: GetRealtimeHistogramTimeseries_Param_REALTIMEHISTOGRAMMETRICID,
        filters]: [String]? = nil
    ) async throws -> (GetRealTimeHistogramTimeseriesResponse, HTTPURLResponse) {
        return try await self.getRealtimeHistogramTimeseriesWithResponse(REALTIMEHISTOGRAMMETRICID: REALTIMEHISTOGRAMMETRICID, filters]: filters], options: RequestOptions())
    }

    /// GET /data/v1/realtime/metrics/{REALTIME_METRIC_ID}/timeseries
    func getRealtimeTimeseries(
        REALTIMEMETRICID: GetRealtimeTimeseries_Param_REALTIMEMETRICID,
        filters]: [String]? = nil,
        timestamp: Int32? = nil
    ) async throws -> GetRealTimeTimeseriesResponse {
        return try await self.getRealtimeTimeseries(REALTIMEMETRICID: REALTIMEMETRICID, filters]: filters], timestamp: timestamp, options: RequestOptions())
    }

    /// GET /data/v1/realtime/metrics/{REALTIME_METRIC_ID}/timeseries
    func getRealtimeTimeseriesWithResponse(
        REALTIMEMETRICID: GetRealtimeTimeseries_Param_REALTIMEMETRICID,
        filters]: [String]? = nil,
        timestamp: Int32? = nil
    ) async throws -> (GetRealTimeTimeseriesResponse, HTTPURLResponse) {
        return try await self.getRealtimeTimeseriesWithResponse(REALTIMEMETRICID: REALTIMEMETRICID, filters]: filters], timestamp: timestamp, options: RequestOptions())
    }
}
