package com.mux.sdk.api

import com.mux.sdk.models.*
import okhttp3.Response

public interface MetricsApi {
    /** GET /data/v1/metrics/{METRIC_ID}/breakdown */
    suspend fun listBreakdownValues(
        METRICID: ListBreakdownValues_Param_METRICID,
        groupBy: ListBreakdownValues_Param_GroupBy?,
        measurement: ListBreakdownValues_Param_Measurement?,
        filters]: List<String>?,
        metricFilters]: List<String>?,
        limit: Int?,
        page: Int?,
        orderBy: ListBreakdownValues_Param_OrderBy?,
        orderDirection: ListBreakdownValues_Param_OrderDirection?,
        timeframe]: List<String>?,
        options: RequestOptions
    ): ListBreakdownValuesResponse

    /** GET /data/v1/metrics/{METRIC_ID}/breakdown */
    suspend fun listBreakdownValuesWithResponse(
        METRICID: ListBreakdownValues_Param_METRICID,
        groupBy: ListBreakdownValues_Param_GroupBy?,
        measurement: ListBreakdownValues_Param_Measurement?,
        filters]: List<String>?,
        metricFilters]: List<String>?,
        limit: Int?,
        page: Int?,
        orderBy: ListBreakdownValues_Param_OrderBy?,
        orderDirection: ListBreakdownValues_Param_OrderDirection?,
        timeframe]: List<String>?,
        options: RequestOptions
    ): Pair<ListBreakdownValuesResponse, Response>

    /** GET /data/v1/metrics/{METRIC_ID}/overall */
    suspend fun getOverallValues(
        METRICID: GetOverallValues_Param_METRICID,
        timeframe]: List<String>?,
        filters]: List<String>?,
        metricFilters]: List<String>?,
        measurement: GetOverallValues_Param_Measurement?,
        options: RequestOptions
    ): GetOverallValuesResponse

    /** GET /data/v1/metrics/{METRIC_ID}/overall */
    suspend fun getOverallValuesWithResponse(
        METRICID: GetOverallValues_Param_METRICID,
        timeframe]: List<String>?,
        filters]: List<String>?,
        metricFilters]: List<String>?,
        measurement: GetOverallValues_Param_Measurement?,
        options: RequestOptions
    ): Pair<GetOverallValuesResponse, Response>

    /** GET /data/v1/metrics/{METRIC_ID}/insights */
    suspend fun listInsights(
        METRICID: ListInsights_Param_METRICID,
        measurement: ListInsights_Param_Measurement?,
        orderDirection: ListInsights_Param_OrderDirection?,
        timeframe]: List<String>?,
        filters]: List<String>?,
        metricFilters]: List<String>?,
        options: RequestOptions
    ): ListInsightsResponse

    /** GET /data/v1/metrics/{METRIC_ID}/insights */
    suspend fun listInsightsWithResponse(
        METRICID: ListInsights_Param_METRICID,
        measurement: ListInsights_Param_Measurement?,
        orderDirection: ListInsights_Param_OrderDirection?,
        timeframe]: List<String>?,
        filters]: List<String>?,
        metricFilters]: List<String>?,
        options: RequestOptions
    ): Pair<ListInsightsResponse, Response>

    /** GET /data/v1/metrics/{METRIC_ID}/timeseries */
    suspend fun getMetricTimeseriesData(
        METRICID: GetMetricTimeseriesData_Param_METRICID,
        timeframe]: List<String>?,
        filters]: List<String>?,
        metricFilters]: List<String>?,
        measurement: GetMetricTimeseriesData_Param_Measurement?,
        orderDirection: GetMetricTimeseriesData_Param_OrderDirection?,
        groupBy: GetMetricTimeseriesData_Param_GroupBy?,
        options: RequestOptions
    ): GetMetricTimeseriesDataResponse

    /** GET /data/v1/metrics/{METRIC_ID}/timeseries */
    suspend fun getMetricTimeseriesDataWithResponse(
        METRICID: GetMetricTimeseriesData_Param_METRICID,
        timeframe]: List<String>?,
        filters]: List<String>?,
        metricFilters]: List<String>?,
        measurement: GetMetricTimeseriesData_Param_Measurement?,
        orderDirection: GetMetricTimeseriesData_Param_OrderDirection?,
        groupBy: GetMetricTimeseriesData_Param_GroupBy?,
        options: RequestOptions
    ): Pair<GetMetricTimeseriesDataResponse, Response>

    /** GET /data/v1/metrics/comparison */
    suspend fun listAllMetricValues(
        timeframe]: List<String>?,
        filters]: List<String>?,
        metricFilters]: List<String>?,
        dimension: ListAllMetricValues_Param_Dimension?,
        value: String?,
        options: RequestOptions
    ): ListAllMetricValuesResponse

    /** GET /data/v1/metrics/comparison */
    suspend fun listAllMetricValuesWithResponse(
        timeframe]: List<String>?,
        filters]: List<String>?,
        metricFilters]: List<String>?,
        dimension: ListAllMetricValues_Param_Dimension?,
        value: String?,
        options: RequestOptions
    ): Pair<ListAllMetricValuesResponse, Response>
}
