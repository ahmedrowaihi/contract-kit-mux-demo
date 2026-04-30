package com.mux.sdk.api

import com.mux.sdk.models.*
import okhttp3.Response

/** GET /data/v1/metrics/{METRIC_ID}/breakdown */
public suspend fun MetricsApi.listBreakdownValues(
    METRICID: ListBreakdownValues_Param_METRICID,
    groupBy: ListBreakdownValues_Param_GroupBy?,
    measurement: ListBreakdownValues_Param_Measurement?,
    filters]: List<String>?,
    metricFilters]: List<String>?,
    limit: Int?,
    page: Int?,
    orderBy: ListBreakdownValues_Param_OrderBy?,
    orderDirection: ListBreakdownValues_Param_OrderDirection?,
    timeframe]: List<String>?
): ListBreakdownValuesResponse {
    return this.listBreakdownValues(METRICID = METRICID, groupBy = groupBy, measurement = measurement, filters] = filters], metricFilters] = metricFilters], limit = limit, page = page, orderBy = orderBy, orderDirection = orderDirection, timeframe] = timeframe], options = RequestOptions())
}

/** GET /data/v1/metrics/{METRIC_ID}/breakdown */
public suspend fun MetricsApi.listBreakdownValuesWithResponse(
    METRICID: ListBreakdownValues_Param_METRICID,
    groupBy: ListBreakdownValues_Param_GroupBy?,
    measurement: ListBreakdownValues_Param_Measurement?,
    filters]: List<String>?,
    metricFilters]: List<String>?,
    limit: Int?,
    page: Int?,
    orderBy: ListBreakdownValues_Param_OrderBy?,
    orderDirection: ListBreakdownValues_Param_OrderDirection?,
    timeframe]: List<String>?
): Pair<ListBreakdownValuesResponse, Response> {
    return this.listBreakdownValuesWithResponse(METRICID = METRICID, groupBy = groupBy, measurement = measurement, filters] = filters], metricFilters] = metricFilters], limit = limit, page = page, orderBy = orderBy, orderDirection = orderDirection, timeframe] = timeframe], options = RequestOptions())
}

/** GET /data/v1/metrics/{METRIC_ID}/overall */
public suspend fun MetricsApi.getOverallValues(
    METRICID: GetOverallValues_Param_METRICID,
    timeframe]: List<String>?,
    filters]: List<String>?,
    metricFilters]: List<String>?,
    measurement: GetOverallValues_Param_Measurement?
): GetOverallValuesResponse {
    return this.getOverallValues(METRICID = METRICID, timeframe] = timeframe], filters] = filters], metricFilters] = metricFilters], measurement = measurement, options = RequestOptions())
}

/** GET /data/v1/metrics/{METRIC_ID}/overall */
public suspend fun MetricsApi.getOverallValuesWithResponse(
    METRICID: GetOverallValues_Param_METRICID,
    timeframe]: List<String>?,
    filters]: List<String>?,
    metricFilters]: List<String>?,
    measurement: GetOverallValues_Param_Measurement?
): Pair<GetOverallValuesResponse, Response> {
    return this.getOverallValuesWithResponse(METRICID = METRICID, timeframe] = timeframe], filters] = filters], metricFilters] = metricFilters], measurement = measurement, options = RequestOptions())
}

/** GET /data/v1/metrics/{METRIC_ID}/insights */
public suspend fun MetricsApi.listInsights(
    METRICID: ListInsights_Param_METRICID,
    measurement: ListInsights_Param_Measurement?,
    orderDirection: ListInsights_Param_OrderDirection?,
    timeframe]: List<String>?,
    filters]: List<String>?,
    metricFilters]: List<String>?
): ListInsightsResponse {
    return this.listInsights(METRICID = METRICID, measurement = measurement, orderDirection = orderDirection, timeframe] = timeframe], filters] = filters], metricFilters] = metricFilters], options = RequestOptions())
}

/** GET /data/v1/metrics/{METRIC_ID}/insights */
public suspend fun MetricsApi.listInsightsWithResponse(
    METRICID: ListInsights_Param_METRICID,
    measurement: ListInsights_Param_Measurement?,
    orderDirection: ListInsights_Param_OrderDirection?,
    timeframe]: List<String>?,
    filters]: List<String>?,
    metricFilters]: List<String>?
): Pair<ListInsightsResponse, Response> {
    return this.listInsightsWithResponse(METRICID = METRICID, measurement = measurement, orderDirection = orderDirection, timeframe] = timeframe], filters] = filters], metricFilters] = metricFilters], options = RequestOptions())
}

/** GET /data/v1/metrics/{METRIC_ID}/timeseries */
public suspend fun MetricsApi.getMetricTimeseriesData(
    METRICID: GetMetricTimeseriesData_Param_METRICID,
    timeframe]: List<String>?,
    filters]: List<String>?,
    metricFilters]: List<String>?,
    measurement: GetMetricTimeseriesData_Param_Measurement?,
    orderDirection: GetMetricTimeseriesData_Param_OrderDirection?,
    groupBy: GetMetricTimeseriesData_Param_GroupBy?
): GetMetricTimeseriesDataResponse {
    return this.getMetricTimeseriesData(METRICID = METRICID, timeframe] = timeframe], filters] = filters], metricFilters] = metricFilters], measurement = measurement, orderDirection = orderDirection, groupBy = groupBy, options = RequestOptions())
}

/** GET /data/v1/metrics/{METRIC_ID}/timeseries */
public suspend fun MetricsApi.getMetricTimeseriesDataWithResponse(
    METRICID: GetMetricTimeseriesData_Param_METRICID,
    timeframe]: List<String>?,
    filters]: List<String>?,
    metricFilters]: List<String>?,
    measurement: GetMetricTimeseriesData_Param_Measurement?,
    orderDirection: GetMetricTimeseriesData_Param_OrderDirection?,
    groupBy: GetMetricTimeseriesData_Param_GroupBy?
): Pair<GetMetricTimeseriesDataResponse, Response> {
    return this.getMetricTimeseriesDataWithResponse(METRICID = METRICID, timeframe] = timeframe], filters] = filters], metricFilters] = metricFilters], measurement = measurement, orderDirection = orderDirection, groupBy = groupBy, options = RequestOptions())
}

/** GET /data/v1/metrics/comparison */
public suspend fun MetricsApi.listAllMetricValues(
    timeframe]: List<String>?,
    filters]: List<String>?,
    metricFilters]: List<String>?,
    dimension: ListAllMetricValues_Param_Dimension?,
    value: String?
): ListAllMetricValuesResponse {
    return this.listAllMetricValues(timeframe] = timeframe], filters] = filters], metricFilters] = metricFilters], dimension = dimension, value = value, options = RequestOptions())
}

/** GET /data/v1/metrics/comparison */
public suspend fun MetricsApi.listAllMetricValuesWithResponse(
    timeframe]: List<String>?,
    filters]: List<String>?,
    metricFilters]: List<String>?,
    dimension: ListAllMetricValues_Param_Dimension?,
    value: String?
): Pair<ListAllMetricValuesResponse, Response> {
    return this.listAllMetricValuesWithResponse(timeframe] = timeframe], filters] = filters], metricFilters] = metricFilters], dimension = dimension, value = value, options = RequestOptions())
}
