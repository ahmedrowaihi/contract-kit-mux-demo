package com.mux.sdk.api

import com.mux.sdk.models.*
import okhttp3.Response

public interface MonitoringApi {
    /** GET /data/v1/monitoring/dimensions */
    suspend fun listMonitoringDimensions(
        options: RequestOptions
    ): ListMonitoringDimensionsResponse

    /** GET /data/v1/monitoring/dimensions */
    suspend fun listMonitoringDimensionsWithResponse(
        options: RequestOptions
    ): Pair<ListMonitoringDimensionsResponse, Response>

    /** GET /data/v1/monitoring/metrics */
    suspend fun listMonitoringMetrics(
        options: RequestOptions
    ): ListMonitoringMetricsResponse

    /** GET /data/v1/monitoring/metrics */
    suspend fun listMonitoringMetricsWithResponse(
        options: RequestOptions
    ): Pair<ListMonitoringMetricsResponse, Response>

    /** GET /data/v1/monitoring/metrics/{MONITORING_METRIC_ID}/breakdown */
    suspend fun getMonitoringBreakdown(
        MONITORINGMETRICID: GetMonitoringBreakdown_Param_MONITORINGMETRICID,
        dimension: GetMonitoringBreakdown_Param_Dimension?,
        timestamp: Int?,
        filters]: List<String>?,
        orderBy: GetMonitoringBreakdown_Param_OrderBy?,
        orderDirection: GetMonitoringBreakdown_Param_OrderDirection?,
        options: RequestOptions
    ): GetMonitoringBreakdownResponse

    /** GET /data/v1/monitoring/metrics/{MONITORING_METRIC_ID}/breakdown */
    suspend fun getMonitoringBreakdownWithResponse(
        MONITORINGMETRICID: GetMonitoringBreakdown_Param_MONITORINGMETRICID,
        dimension: GetMonitoringBreakdown_Param_Dimension?,
        timestamp: Int?,
        filters]: List<String>?,
        orderBy: GetMonitoringBreakdown_Param_OrderBy?,
        orderDirection: GetMonitoringBreakdown_Param_OrderDirection?,
        options: RequestOptions
    ): Pair<GetMonitoringBreakdownResponse, Response>

    /** GET /data/v1/monitoring/metrics/{MONITORING_METRIC_ID}/breakdown-timeseries */
    suspend fun getMonitoringBreakdownTimeseries(
        MONITORINGMETRICID: GetMonitoringBreakdownTimeseries_Param_MONITORINGMETRICID,
        dimension: GetMonitoringBreakdownTimeseries_Param_Dimension?,
        timeframe]: List<String>?,
        filters]: List<String>?,
        limit: Int?,
        orderBy: GetMonitoringBreakdownTimeseries_Param_OrderBy?,
        orderDirection: GetMonitoringBreakdownTimeseries_Param_OrderDirection?,
        options: RequestOptions
    ): GetMonitoringBreakdownTimeseriesResponse

    /** GET /data/v1/monitoring/metrics/{MONITORING_METRIC_ID}/breakdown-timeseries */
    suspend fun getMonitoringBreakdownTimeseriesWithResponse(
        MONITORINGMETRICID: GetMonitoringBreakdownTimeseries_Param_MONITORINGMETRICID,
        dimension: GetMonitoringBreakdownTimeseries_Param_Dimension?,
        timeframe]: List<String>?,
        filters]: List<String>?,
        limit: Int?,
        orderBy: GetMonitoringBreakdownTimeseries_Param_OrderBy?,
        orderDirection: GetMonitoringBreakdownTimeseries_Param_OrderDirection?,
        options: RequestOptions
    ): Pair<GetMonitoringBreakdownTimeseriesResponse, Response>

    /** GET /data/v1/monitoring/metrics/{MONITORING_HISTOGRAM_METRIC_ID}/histogram-timeseries */
    suspend fun getMonitoringHistogramTimeseries(
        MONITORINGHISTOGRAMMETRICID: GetMonitoringHistogramTimeseries_Param_MONITORINGHISTOGRAMMETRICID,
        filters]: List<String>?,
        options: RequestOptions
    ): GetMonitoringHistogramTimeseriesResponse

    /** GET /data/v1/monitoring/metrics/{MONITORING_HISTOGRAM_METRIC_ID}/histogram-timeseries */
    suspend fun getMonitoringHistogramTimeseriesWithResponse(
        MONITORINGHISTOGRAMMETRICID: GetMonitoringHistogramTimeseries_Param_MONITORINGHISTOGRAMMETRICID,
        filters]: List<String>?,
        options: RequestOptions
    ): Pair<GetMonitoringHistogramTimeseriesResponse, Response>

    /** GET /data/v1/monitoring/metrics/{MONITORING_METRIC_ID}/timeseries */
    suspend fun getMonitoringTimeseries(
        MONITORINGMETRICID: GetMonitoringTimeseries_Param_MONITORINGMETRICID,
        filters]: List<String>?,
        timestamp: Int?,
        options: RequestOptions
    ): GetMonitoringTimeseriesResponse

    /** GET /data/v1/monitoring/metrics/{MONITORING_METRIC_ID}/timeseries */
    suspend fun getMonitoringTimeseriesWithResponse(
        MONITORINGMETRICID: GetMonitoringTimeseries_Param_MONITORINGMETRICID,
        filters]: List<String>?,
        timestamp: Int?,
        options: RequestOptions
    ): Pair<GetMonitoringTimeseriesResponse, Response>
}
