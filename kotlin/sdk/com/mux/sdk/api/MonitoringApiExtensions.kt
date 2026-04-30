package com.mux.sdk.api

import com.mux.sdk.models.*
import okhttp3.Response

/** GET /data/v1/monitoring/dimensions */
public suspend fun MonitoringApi.listMonitoringDimensions(): ListMonitoringDimensionsResponse {
    return this.listMonitoringDimensions(options = RequestOptions())
}

/** GET /data/v1/monitoring/dimensions */
public suspend fun MonitoringApi.listMonitoringDimensionsWithResponse(): Pair<ListMonitoringDimensionsResponse, Response> {
    return this.listMonitoringDimensionsWithResponse(options = RequestOptions())
}

/** GET /data/v1/monitoring/metrics */
public suspend fun MonitoringApi.listMonitoringMetrics(): ListMonitoringMetricsResponse {
    return this.listMonitoringMetrics(options = RequestOptions())
}

/** GET /data/v1/monitoring/metrics */
public suspend fun MonitoringApi.listMonitoringMetricsWithResponse(): Pair<ListMonitoringMetricsResponse, Response> {
    return this.listMonitoringMetricsWithResponse(options = RequestOptions())
}

/** GET /data/v1/monitoring/metrics/{MONITORING_METRIC_ID}/breakdown */
public suspend fun MonitoringApi.getMonitoringBreakdown(
    MONITORINGMETRICID: GetMonitoringBreakdown_Param_MONITORINGMETRICID,
    dimension: GetMonitoringBreakdown_Param_Dimension?,
    timestamp: Int?,
    filters]: List<String>?,
    orderBy: GetMonitoringBreakdown_Param_OrderBy?,
    orderDirection: GetMonitoringBreakdown_Param_OrderDirection?
): GetMonitoringBreakdownResponse {
    return this.getMonitoringBreakdown(MONITORINGMETRICID = MONITORINGMETRICID, dimension = dimension, timestamp = timestamp, filters] = filters], orderBy = orderBy, orderDirection = orderDirection, options = RequestOptions())
}

/** GET /data/v1/monitoring/metrics/{MONITORING_METRIC_ID}/breakdown */
public suspend fun MonitoringApi.getMonitoringBreakdownWithResponse(
    MONITORINGMETRICID: GetMonitoringBreakdown_Param_MONITORINGMETRICID,
    dimension: GetMonitoringBreakdown_Param_Dimension?,
    timestamp: Int?,
    filters]: List<String>?,
    orderBy: GetMonitoringBreakdown_Param_OrderBy?,
    orderDirection: GetMonitoringBreakdown_Param_OrderDirection?
): Pair<GetMonitoringBreakdownResponse, Response> {
    return this.getMonitoringBreakdownWithResponse(MONITORINGMETRICID = MONITORINGMETRICID, dimension = dimension, timestamp = timestamp, filters] = filters], orderBy = orderBy, orderDirection = orderDirection, options = RequestOptions())
}

/** GET /data/v1/monitoring/metrics/{MONITORING_METRIC_ID}/breakdown-timeseries */
public suspend fun MonitoringApi.getMonitoringBreakdownTimeseries(
    MONITORINGMETRICID: GetMonitoringBreakdownTimeseries_Param_MONITORINGMETRICID,
    dimension: GetMonitoringBreakdownTimeseries_Param_Dimension?,
    timeframe]: List<String>?,
    filters]: List<String>?,
    limit: Int?,
    orderBy: GetMonitoringBreakdownTimeseries_Param_OrderBy?,
    orderDirection: GetMonitoringBreakdownTimeseries_Param_OrderDirection?
): GetMonitoringBreakdownTimeseriesResponse {
    return this.getMonitoringBreakdownTimeseries(MONITORINGMETRICID = MONITORINGMETRICID, dimension = dimension, timeframe] = timeframe], filters] = filters], limit = limit, orderBy = orderBy, orderDirection = orderDirection, options = RequestOptions())
}

/** GET /data/v1/monitoring/metrics/{MONITORING_METRIC_ID}/breakdown-timeseries */
public suspend fun MonitoringApi.getMonitoringBreakdownTimeseriesWithResponse(
    MONITORINGMETRICID: GetMonitoringBreakdownTimeseries_Param_MONITORINGMETRICID,
    dimension: GetMonitoringBreakdownTimeseries_Param_Dimension?,
    timeframe]: List<String>?,
    filters]: List<String>?,
    limit: Int?,
    orderBy: GetMonitoringBreakdownTimeseries_Param_OrderBy?,
    orderDirection: GetMonitoringBreakdownTimeseries_Param_OrderDirection?
): Pair<GetMonitoringBreakdownTimeseriesResponse, Response> {
    return this.getMonitoringBreakdownTimeseriesWithResponse(MONITORINGMETRICID = MONITORINGMETRICID, dimension = dimension, timeframe] = timeframe], filters] = filters], limit = limit, orderBy = orderBy, orderDirection = orderDirection, options = RequestOptions())
}

/** GET /data/v1/monitoring/metrics/{MONITORING_HISTOGRAM_METRIC_ID}/histogram-timeseries */
public suspend fun MonitoringApi.getMonitoringHistogramTimeseries(
    MONITORINGHISTOGRAMMETRICID: GetMonitoringHistogramTimeseries_Param_MONITORINGHISTOGRAMMETRICID,
    filters]: List<String>?
): GetMonitoringHistogramTimeseriesResponse {
    return this.getMonitoringHistogramTimeseries(MONITORINGHISTOGRAMMETRICID = MONITORINGHISTOGRAMMETRICID, filters] = filters], options = RequestOptions())
}

/** GET /data/v1/monitoring/metrics/{MONITORING_HISTOGRAM_METRIC_ID}/histogram-timeseries */
public suspend fun MonitoringApi.getMonitoringHistogramTimeseriesWithResponse(
    MONITORINGHISTOGRAMMETRICID: GetMonitoringHistogramTimeseries_Param_MONITORINGHISTOGRAMMETRICID,
    filters]: List<String>?
): Pair<GetMonitoringHistogramTimeseriesResponse, Response> {
    return this.getMonitoringHistogramTimeseriesWithResponse(MONITORINGHISTOGRAMMETRICID = MONITORINGHISTOGRAMMETRICID, filters] = filters], options = RequestOptions())
}

/** GET /data/v1/monitoring/metrics/{MONITORING_METRIC_ID}/timeseries */
public suspend fun MonitoringApi.getMonitoringTimeseries(
    MONITORINGMETRICID: GetMonitoringTimeseries_Param_MONITORINGMETRICID,
    filters]: List<String>?,
    timestamp: Int?
): GetMonitoringTimeseriesResponse {
    return this.getMonitoringTimeseries(MONITORINGMETRICID = MONITORINGMETRICID, filters] = filters], timestamp = timestamp, options = RequestOptions())
}

/** GET /data/v1/monitoring/metrics/{MONITORING_METRIC_ID}/timeseries */
public suspend fun MonitoringApi.getMonitoringTimeseriesWithResponse(
    MONITORINGMETRICID: GetMonitoringTimeseries_Param_MONITORINGMETRICID,
    filters]: List<String>?,
    timestamp: Int?
): Pair<GetMonitoringTimeseriesResponse, Response> {
    return this.getMonitoringTimeseriesWithResponse(MONITORINGMETRICID = MONITORINGMETRICID, filters] = filters], timestamp = timestamp, options = RequestOptions())
}
