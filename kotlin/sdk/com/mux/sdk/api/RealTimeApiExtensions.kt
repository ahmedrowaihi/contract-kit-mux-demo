package com.mux.sdk.api

import com.mux.sdk.models.*
import okhttp3.Response

/** GET /data/v1/realtime/dimensions */
public suspend fun RealTimeApi.listRealtimeDimensions(): ListRealTimeDimensionsResponse {
    return this.listRealtimeDimensions(options = RequestOptions())
}

/** GET /data/v1/realtime/dimensions */
public suspend fun RealTimeApi.listRealtimeDimensionsWithResponse(): Pair<ListRealTimeDimensionsResponse, Response> {
    return this.listRealtimeDimensionsWithResponse(options = RequestOptions())
}

/** GET /data/v1/realtime/metrics */
public suspend fun RealTimeApi.listRealtimeMetrics(): ListRealTimeMetricsResponse {
    return this.listRealtimeMetrics(options = RequestOptions())
}

/** GET /data/v1/realtime/metrics */
public suspend fun RealTimeApi.listRealtimeMetricsWithResponse(): Pair<ListRealTimeMetricsResponse, Response> {
    return this.listRealtimeMetricsWithResponse(options = RequestOptions())
}

/** GET /data/v1/realtime/metrics/{REALTIME_METRIC_ID}/breakdown */
public suspend fun RealTimeApi.getRealtimeBreakdown(
    REALTIMEMETRICID: GetRealtimeBreakdown_Param_REALTIMEMETRICID,
    dimension: GetRealtimeBreakdown_Param_Dimension?,
    timestamp: Int?,
    filters]: List<String>?,
    orderBy: GetRealtimeBreakdown_Param_OrderBy?,
    orderDirection: GetRealtimeBreakdown_Param_OrderDirection?
): GetRealTimeBreakdownResponse {
    return this.getRealtimeBreakdown(REALTIMEMETRICID = REALTIMEMETRICID, dimension = dimension, timestamp = timestamp, filters] = filters], orderBy = orderBy, orderDirection = orderDirection, options = RequestOptions())
}

/** GET /data/v1/realtime/metrics/{REALTIME_METRIC_ID}/breakdown */
public suspend fun RealTimeApi.getRealtimeBreakdownWithResponse(
    REALTIMEMETRICID: GetRealtimeBreakdown_Param_REALTIMEMETRICID,
    dimension: GetRealtimeBreakdown_Param_Dimension?,
    timestamp: Int?,
    filters]: List<String>?,
    orderBy: GetRealtimeBreakdown_Param_OrderBy?,
    orderDirection: GetRealtimeBreakdown_Param_OrderDirection?
): Pair<GetRealTimeBreakdownResponse, Response> {
    return this.getRealtimeBreakdownWithResponse(REALTIMEMETRICID = REALTIMEMETRICID, dimension = dimension, timestamp = timestamp, filters] = filters], orderBy = orderBy, orderDirection = orderDirection, options = RequestOptions())
}

/** GET /data/v1/realtime/metrics/{REALTIME_HISTOGRAM_METRIC_ID}/histogram-timeseries */
public suspend fun RealTimeApi.getRealtimeHistogramTimeseries(
    REALTIMEHISTOGRAMMETRICID: GetRealtimeHistogramTimeseries_Param_REALTIMEHISTOGRAMMETRICID,
    filters]: List<String>?
): GetRealTimeHistogramTimeseriesResponse {
    return this.getRealtimeHistogramTimeseries(REALTIMEHISTOGRAMMETRICID = REALTIMEHISTOGRAMMETRICID, filters] = filters], options = RequestOptions())
}

/** GET /data/v1/realtime/metrics/{REALTIME_HISTOGRAM_METRIC_ID}/histogram-timeseries */
public suspend fun RealTimeApi.getRealtimeHistogramTimeseriesWithResponse(
    REALTIMEHISTOGRAMMETRICID: GetRealtimeHistogramTimeseries_Param_REALTIMEHISTOGRAMMETRICID,
    filters]: List<String>?
): Pair<GetRealTimeHistogramTimeseriesResponse, Response> {
    return this.getRealtimeHistogramTimeseriesWithResponse(REALTIMEHISTOGRAMMETRICID = REALTIMEHISTOGRAMMETRICID, filters] = filters], options = RequestOptions())
}

/** GET /data/v1/realtime/metrics/{REALTIME_METRIC_ID}/timeseries */
public suspend fun RealTimeApi.getRealtimeTimeseries(
    REALTIMEMETRICID: GetRealtimeTimeseries_Param_REALTIMEMETRICID,
    filters]: List<String>?,
    timestamp: Int?
): GetRealTimeTimeseriesResponse {
    return this.getRealtimeTimeseries(REALTIMEMETRICID = REALTIMEMETRICID, filters] = filters], timestamp = timestamp, options = RequestOptions())
}

/** GET /data/v1/realtime/metrics/{REALTIME_METRIC_ID}/timeseries */
public suspend fun RealTimeApi.getRealtimeTimeseriesWithResponse(
    REALTIMEMETRICID: GetRealtimeTimeseries_Param_REALTIMEMETRICID,
    filters]: List<String>?,
    timestamp: Int?
): Pair<GetRealTimeTimeseriesResponse, Response> {
    return this.getRealtimeTimeseriesWithResponse(REALTIMEMETRICID = REALTIMEMETRICID, filters] = filters], timestamp = timestamp, options = RequestOptions())
}
