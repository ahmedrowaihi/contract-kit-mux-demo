package com.mux.sdk.api

import com.mux.sdk.models.*
import okhttp3.Response

public interface RealTimeApi {
    /** GET /data/v1/realtime/dimensions */
    suspend fun listRealtimeDimensions(
        options: RequestOptions
    ): ListRealTimeDimensionsResponse

    /** GET /data/v1/realtime/dimensions */
    suspend fun listRealtimeDimensionsWithResponse(
        options: RequestOptions
    ): Pair<ListRealTimeDimensionsResponse, Response>

    /** GET /data/v1/realtime/metrics */
    suspend fun listRealtimeMetrics(
        options: RequestOptions
    ): ListRealTimeMetricsResponse

    /** GET /data/v1/realtime/metrics */
    suspend fun listRealtimeMetricsWithResponse(
        options: RequestOptions
    ): Pair<ListRealTimeMetricsResponse, Response>

    /** GET /data/v1/realtime/metrics/{REALTIME_METRIC_ID}/breakdown */
    suspend fun getRealtimeBreakdown(
        REALTIMEMETRICID: GetRealtimeBreakdown_Param_REALTIMEMETRICID,
        dimension: GetRealtimeBreakdown_Param_Dimension?,
        timestamp: Int?,
        filters]: List<String>?,
        orderBy: GetRealtimeBreakdown_Param_OrderBy?,
        orderDirection: GetRealtimeBreakdown_Param_OrderDirection?,
        options: RequestOptions
    ): GetRealTimeBreakdownResponse

    /** GET /data/v1/realtime/metrics/{REALTIME_METRIC_ID}/breakdown */
    suspend fun getRealtimeBreakdownWithResponse(
        REALTIMEMETRICID: GetRealtimeBreakdown_Param_REALTIMEMETRICID,
        dimension: GetRealtimeBreakdown_Param_Dimension?,
        timestamp: Int?,
        filters]: List<String>?,
        orderBy: GetRealtimeBreakdown_Param_OrderBy?,
        orderDirection: GetRealtimeBreakdown_Param_OrderDirection?,
        options: RequestOptions
    ): Pair<GetRealTimeBreakdownResponse, Response>

    /** GET /data/v1/realtime/metrics/{REALTIME_HISTOGRAM_METRIC_ID}/histogram-timeseries */
    suspend fun getRealtimeHistogramTimeseries(
        REALTIMEHISTOGRAMMETRICID: GetRealtimeHistogramTimeseries_Param_REALTIMEHISTOGRAMMETRICID,
        filters]: List<String>?,
        options: RequestOptions
    ): GetRealTimeHistogramTimeseriesResponse

    /** GET /data/v1/realtime/metrics/{REALTIME_HISTOGRAM_METRIC_ID}/histogram-timeseries */
    suspend fun getRealtimeHistogramTimeseriesWithResponse(
        REALTIMEHISTOGRAMMETRICID: GetRealtimeHistogramTimeseries_Param_REALTIMEHISTOGRAMMETRICID,
        filters]: List<String>?,
        options: RequestOptions
    ): Pair<GetRealTimeHistogramTimeseriesResponse, Response>

    /** GET /data/v1/realtime/metrics/{REALTIME_METRIC_ID}/timeseries */
    suspend fun getRealtimeTimeseries(
        REALTIMEMETRICID: GetRealtimeTimeseries_Param_REALTIMEMETRICID,
        filters]: List<String>?,
        timestamp: Int?,
        options: RequestOptions
    ): GetRealTimeTimeseriesResponse

    /** GET /data/v1/realtime/metrics/{REALTIME_METRIC_ID}/timeseries */
    suspend fun getRealtimeTimeseriesWithResponse(
        REALTIMEMETRICID: GetRealtimeTimeseries_Param_REALTIMEMETRICID,
        filters]: List<String>?,
        timestamp: Int?,
        options: RequestOptions
    ): Pair<GetRealTimeTimeseriesResponse, Response>
}
